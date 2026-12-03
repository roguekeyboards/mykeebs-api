package artisans_test

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("An artisan on a build", func() {
	var (
		resp       *http.Response
		client     *api.ArtisansClient
		builds     *api.BuildsClient
		ownerID    string
		ownerToken string
		artisanID  string
		keyboardID string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewArtisansClient()
		builds = api.NewBuildsClient()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())

		artisanID = "build-artisan-" + uuid.NewString()
		Expect(db.SeedArtisan(ctx, ownerID, artisanID, "", "private")).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, artisanID)).To(Succeed())
		})

		keyboardID = "build-artisan-keyboard-" + uuid.NewString()
		Expect(db.SeedKeyboard(ctx, ownerID, keyboardID, "private")).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteKeyboard(ctx, ownerID, keyboardID)).To(Succeed())
		})
	})

	Context("given no build uses the delivered artisan", func() {
		When("the owner gets the artisan", func() {
			BeforeEach(func(ctx SpecContext) {
				var err error
				resp, err = client.Get(ctx, ownerID, artisanID, ownerToken)
				Expect(err).NotTo(HaveOccurred())
			})

			It("reports it available", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(decodeArtisan(resp).Available).To(BeTrue())
			})
		})
	})

	Context("given an artisan id that isn't in the caller's collection", func() {
		When("the owner creates a build with it", func() {
			BeforeEach(func(ctx SpecContext) {
				var err error
				resp, err = builds.Create(ctx, ownerID, ownerToken,
					`{"keyboard":"`+keyboardID+`","visibility":"private","artisans":["`+uuid.NewString()+`"]}`)
				Expect(err).NotTo(HaveOccurred())
			})

			It("returns 400 naming the artisan", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))

				var got struct {
					InvalidParams []struct {
						Name string `json:"name"`
					} `json:"invalid_params"`
				}
				Expect(json.NewDecoder(resp.Body).Decode(&got)).To(Succeed())
				Expect(got.InvalidParams).To(ConsistOf(HaveField("Name", "artisans[0]")))
			})
		})
	})

	Context("given a build uses the artisan", func() {
		var buildID string
		var buildGone bool

		BeforeEach(func(ctx SpecContext) {
			buildGone = false
			createResp, err := builds.Create(ctx, ownerID, ownerToken,
				`{"keyboard":"`+keyboardID+`","visibility":"private","artisans":["`+artisanID+`"]}`)
			Expect(err).NotTo(HaveOccurred())
			Expect(createResp.StatusCode).To(Equal(http.StatusCreated))
			var created struct {
				ID string `json:"id"`
			}
			Expect(json.NewDecoder(createResp.Body).Decode(&created)).To(Succeed())
			buildID = created.ID
			DeferCleanup(func(ctx SpecContext) {
				if buildGone {
					return
				}
				delResp, err := builds.Delete(ctx, ownerID, buildID, ownerToken)
				Expect(err).NotTo(HaveOccurred())
				Expect(delResp.StatusCode).To(Equal(http.StatusNoContent))
			})
		})

		When("the owner gets the build", func() {
			BeforeEach(func(ctx SpecContext) {
				var err error
				resp, err = builds.Get(ctx, ownerID, buildID, ownerToken)
				Expect(err).NotTo(HaveOccurred())
			})

			It("resolves the artisan and counts its price", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				var got struct {
					Artisans []struct {
						ID       string  `json:"id"`
						Maker    string  `json:"maker"`
						Name     string  `json:"name"`
						Colorway *string `json:"colorway"`
					} `json:"artisans"`
					TotalCost *float64 `json:"total_cost"`
				}
				Expect(json.NewDecoder(resp.Body).Decode(&got)).To(Succeed())
				Expect(got.Artisans).To(HaveLen(1))
				Expect(got.Artisans[0].ID).To(Equal(artisanID))
				Expect(got.Artisans[0].Maker).To(Equal("Rama Works"))
				Expect(got.Artisans[0].Colorway).To(HaveValue(Equal("Copper")))
				Expect(got.TotalCost).To(HaveValue(BeNumerically(">=", 95)))
			})
		})

		When("the owner gets the artisan", func() {
			BeforeEach(func(ctx SpecContext) {
				var err error
				resp, err = client.Get(ctx, ownerID, artisanID, ownerToken)
				Expect(err).NotTo(HaveOccurred())
			})

			It("reports it unavailable", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(decodeArtisan(resp).Available).To(BeFalse())
			})
		})

		Context("given on_delete is left at its default", func() {
			When("the owner deletes the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, artisanID, ownerToken, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 409 listing the build and keeps the artisan", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusConflict))
					var problem struct {
						BuildIDs []string `json:"blocking_build_ids"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&problem)).To(Succeed())
					Expect(problem.BuildIDs).To(ConsistOf(buildID))

					getResp, err := client.Get(ctx, ownerID, artisanID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(getResp.StatusCode).To(Equal(http.StatusOK))
				})
			})
		})

		Context("given on_delete is cascade", func() {
			When("the owner deletes the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, artisanID, ownerToken, "cascade")
					Expect(err).NotTo(HaveOccurred())
				})

				It("deletes the artisan and the build", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					buildGone = true
					var result struct {
						DeletedBuildIDs []string `json:"deleted_build_ids"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&result)).To(Succeed())
					Expect(result.DeletedBuildIDs).To(ConsistOf(buildID))

					buildResp, err := builds.Get(ctx, ownerID, buildID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(buildResp.StatusCode).To(Equal(http.StatusNotFound))

					artisanResp, err := client.Get(ctx, ownerID, artisanID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(artisanResp.StatusCode).To(Equal(http.StatusNotFound))
				})
			})
		})
	})
})
