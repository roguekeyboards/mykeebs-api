package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/ownerprefs"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

type artisanHandlerSuite struct {
	suite.Suite

	repo       *mocks.MockArtisanRepository
	images     *mocks.MockArtisanImageStore
	keycapSets *mocks.MockKeycapSetRepository
	builds     *mocks.MockBuildRepository
	prefs      repository.ProfilePreferences
	usedBy     []repository.Build
}

func (s *artisanHandlerSuite) SetupTest() {
	s.repo = mocks.NewMockArtisanRepository(s.T())
	s.images = mocks.NewMockArtisanImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.builds = mocks.NewMockBuildRepository(s.T())
	s.prefs = repository.ProfilePreferences{Currency: "USD"}
	s.usedBy = nil
	s.builds.EXPECT().List(mock.Anything, "alice", mock.Anything, "", mock.Anything, "").
		RunAndReturn(func(context.Context, string, []repository.Visibility, string, int, string) ([]repository.Build, string, error) {
			return s.usedBy, "", nil
		}).Maybe()
}

func (s *artisanHandlerSuite) mapper() repoapi.Artisan {
	return repoapi.Artisan{Images: s.images, KeycapSetRepo: s.keycapSets}
}

func (s *artisanHandlerSuite) request(ctx context.Context, method, body string, pathValues ...string) *http.Request {
	ctx = ownerprefs.WithPreferences(ctx, s.prefs)
	req := httptest.NewRequestWithContext(ctx, method, "/v1/users/alice/artisans", strings.NewReader(body))
	req.SetPathValue("userId", "alice")
	for i := 0; i+1 < len(pathValues); i += 2 {
		req.SetPathValue(pathValues[i], pathValues[i+1])
	}
	return req
}

func (s *artisanHandlerSuite) ownerCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "alice")
}

func (s *artisanHandlerSuite) otherCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "bob")
}

func (s *artisanHandlerSuite) invalidParams(rec *httptest.ResponseRecorder) []problem.InvalidParam {
	var body struct {
		InvalidParams []problem.InvalidParam `json:"invalid_params"`
	}
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &body))
	return body.InvalidParams
}

type ListArtisansSuite struct {
	artisanHandlerSuite
}

func TestListArtisansSuite(t *testing.T) {
	suite.Run(t, new(ListArtisansSuite))
}

func (s *ListArtisansSuite) serve(ctx context.Context, query string) *httptest.ResponseRecorder {
	req := s.request(ctx, http.MethodGet, "")
	req.URL.RawQuery = query
	rec := httptest.NewRecorder()
	ListArtisans(s.repo, s.builds, s.mapper())(rec, req)
	return rec
}

func (s *ListArtisansSuite) TestOwner_ListsEveryVisibilityWithPrices() {
	s.prefs.ShowPriceToMe = true
	s.repo.EXPECT().
		List(mock.Anything, "alice", mock.MatchedBy(func(vis []repository.Visibility) bool { return len(vis) == 3 }), "", 20, "c1").
		Return([]repository.Artisan{{UserID: "alice", ID: "a1", Maker: "Rama Works", Purchase: repository.ArtisanPurchase{Price: new(35.0)}}}, "next", nil)

	rec := s.serve(s.ownerCtx(), "limit=20&cursor=c1")

	s.Equal(http.StatusOK, rec.Code)
	var page api.ArtisanListPage
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &page))
	s.Require().Len(*page.Items, 1)
	s.Equal(new(35.0), (*page.Items)[0].Purchase.Price)
	s.Equal(new("next"), page.NextCursor)
}

func (s *ListArtisansSuite) TestAvailable_FalseOnlyForArtisanOnCurrentBuild() {
	delivered := repository.ArtisanPurchase{OrderStatus: new("Delivered")}
	s.repo.EXPECT().List(mock.Anything, "alice", mock.Anything, "", 0, "").
		Return([]repository.Artisan{{UserID: "alice", ID: "a1", Purchase: delivered}, {UserID: "alice", ID: "a2", Purchase: delivered}}, "", nil)
	s.usedBy = []repository.Build{{Keyboard: "kb1", Artisans: []string{"a1"}}}

	rec := s.serve(s.ownerCtx(), "")

	s.Equal(http.StatusOK, rec.Code)
	var page api.ArtisanListPage
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &page))
	s.Require().Len(*page.Items, 2)
	s.False((*page.Items)[0].Available)
	s.True((*page.Items)[1].Available)
}

func (s *ListArtisansSuite) TestNonOwnerWithoutShowPriceToOthers_OmitsPrices() {
	s.repo.EXPECT().
		List(mock.Anything, "alice", mock.Anything, "", 0, "").
		Return([]repository.Artisan{{UserID: "alice", ID: "a1", Purchase: repository.ArtisanPurchase{Price: new(35.0)}}}, "", nil)

	rec := s.serve(s.otherCtx(), "")

	s.Equal(http.StatusOK, rec.Code)
	var page api.ArtisanListPage
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &page))
	s.Nil((*page.Items)[0].Purchase)
}

func (s *ListArtisansSuite) TestKeycapSetFilter_PassedToRepository() {
	s.repo.EXPECT().
		List(mock.Anything, "alice", mock.Anything, "ks1", 0, "").
		Return([]repository.Artisan{}, "", nil)

	s.Equal(http.StatusOK, s.serve(s.ownerCtx(), "keycap_set_id=ks1").Code)
}

func (s *ListArtisansSuite) TestInvalidCursor_Returns400() {
	s.repo.EXPECT().List(mock.Anything, "alice", mock.Anything, "", 0, "bad").Return(nil, "", repository.ErrInvalidCursor)

	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), "cursor=bad").Code)
}

func (s *ListArtisansSuite) TestRepositoryError_Returns500() {
	s.repo.EXPECT().List(mock.Anything, "alice", mock.Anything, "", 0, "").Return(nil, "", errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx(), "").Code)
}

type GetArtisanSuite struct {
	artisanHandlerSuite
}

func TestGetArtisanSuite(t *testing.T) {
	suite.Run(t, new(GetArtisanSuite))
}

func (s *GetArtisanSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	GetArtisan(s.repo, s.builds, s.mapper())(rec, s.request(ctx, http.MethodGet, "", "artisanId", "a1"))
	return rec
}

func (s *GetArtisanSuite) TestPublicArtisan_AnonymousSeesItWithKeycapSet() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").
		Return(&repository.Artisan{UserID: "alice", ID: "a1", KeycapSetID: new("ks1"), Visibility: repository.VisibilityPublic}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Metropolis R2"}, nil)

	rec := s.serve(s.T().Context())

	s.Equal(http.StatusOK, rec.Code)
	var got api.Artisan
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Metropolis R2"}, got.KeycapSet)
	s.Nil(got.Visibility)
}

func (s *GetArtisanSuite) TestPrivateArtisan_OtherUserGets404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").
		Return(&repository.Artisan{UserID: "alice", ID: "a1", Visibility: repository.VisibilityPrivate}, nil)

	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}

func (s *GetArtisanSuite) TestNotFound_Returns404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx()).Code)
}

func (s *GetArtisanSuite) TestKeycapSetReadError_Returns500() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").
		Return(&repository.Artisan{UserID: "alice", ID: "a1", KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

type CreateArtisanSuite struct {
	artisanHandlerSuite
}

func TestCreateArtisanSuite(t *testing.T) {
	suite.Run(t, new(CreateArtisanSuite))
}

func (s *CreateArtisanSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	CreateArtisan(s.repo, s.keycapSets, s.mapper())(rec, s.request(ctx, http.MethodPost, body))
	return rec
}

func (s *CreateArtisanSuite) TestSucceeds_WithKeycapSet() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Metropolis R2"}, nil)
	s.repo.EXPECT().
		Create(mock.Anything, mock.MatchedBy(func(a repository.Artisan) bool {
			return a.ID != "" && a.Maker == "Rama Works" && *a.Material == "Brass" && *a.KeycapSetID == "ks1"
		})).
		RunAndReturn(func(_ context.Context, a repository.Artisan) (*repository.Artisan, error) {
			a.UserID = "alice"
			return &a, nil
		})

	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","material":"Brass","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusCreated, rec.Code)
	var got api.Artisan
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.NotEmpty(got.Id)
	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Metropolis R2"}, got.KeycapSet)
}

func (s *CreateArtisanSuite) TestUnknownKeycapSet_Returns400() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal([]problem.InvalidParam{{Name: "keycap_set_id", Reason: "does not reference a keycap set in your collection"}}, s.invalidParams(rec))
}

func (s *CreateArtisanSuite) TestUnapprovedMaterial_Returns400() {
	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","material":"Cheese","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal("material", s.invalidParams(rec)[0].Name)
}

func (s *CreateArtisanSuite) TestDeliveryBeforeOrder_Returns400() {
	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","visibility":"public","purchase":{"order_date":"2026-03-01","delivery_date":"2026-02-01"}}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal("purchase.delivery_date", s.invalidParams(rec)[0].Name)
}

func (s *CreateArtisanSuite) TestKeycapSetReadError_Returns500() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusInternalServerError, rec.Code)
}

func (s *CreateArtisanSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx(), `{"maker":"Rama Works","name":"Enter","visibility":"public"}`).Code)
}

func (s *CreateArtisanSuite) TestInvalidBody_Returns400() {
	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), `{`).Code)
}

func (s *CreateArtisanSuite) TestRepositoryError_Returns500() {
	s.repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","visibility":"public"}`).Code)
}

type UpdateArtisanSuite struct {
	artisanHandlerSuite
	syncer *ipmocks.MockSyncer
}

func (s *UpdateArtisanSuite) SetupTest() {
	s.artisanHandlerSuite.SetupTest()
	s.syncer = ipmocks.NewMockSyncer(s.T())
}

func (s *UpdateArtisanSuite) expectSync() {
	s.syncer.EXPECT().Sync(mock.Anything, imagepublish.Item{Entity: imagekey.Artisan, OwnerID: "alice", ID: "a1"}).Return(nil)
}

func TestUpdateArtisanSuite(t *testing.T) {
	suite.Run(t, new(UpdateArtisanSuite))
}

func (s *UpdateArtisanSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	UpdateArtisan(s.repo, s.keycapSets, s.builds, s.syncer, s.mapper())(rec, s.request(ctx, http.MethodPut, body, "artisanId", "a1"))
	return rec
}

func (s *UpdateArtisanSuite) TestSucceeds() {
	s.expectSync()

	s.repo.EXPECT().
		Update(mock.Anything, mock.MatchedBy(func(a repository.Artisan) bool { return a.ID == "a1" && a.Name == "Renamed" })).
		Return(&repository.Artisan{UserID: "alice", ID: "a1", Name: "Renamed"}, nil)

	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Renamed","visibility":"private"}`)

	s.Equal(http.StatusOK, rec.Code)
}

func (s *UpdateArtisanSuite) TestUnknownKeycapSet_Returns400() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	rec := s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
}

func (s *UpdateArtisanSuite) TestNotFound_Returns404() {
	s.repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx(), `{"maker":"Rama Works","name":"Enter","visibility":"public"}`).Code)
}

func (s *UpdateArtisanSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx(), `{"maker":"Rama Works","name":"Enter","visibility":"public"}`).Code)
}

type DeleteArtisanSuite struct {
	artisanHandlerSuite
}

func TestDeleteArtisanSuite(t *testing.T) {
	suite.Run(t, new(DeleteArtisanSuite))
}

func (s *DeleteArtisanSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	return s.serveQuery(ctx, "")
}

func (s *DeleteArtisanSuite) serveQuery(ctx context.Context, query string) *httptest.ResponseRecorder {
	req := s.request(ctx, http.MethodDelete, "", "artisanId", "a1")
	req.URL.RawQuery = query
	rec := httptest.NewRecorder()
	DeleteArtisan(s.repo, s.builds, mocks.NewMockBuildImageStore(s.T()), s.images)(rec, req)
	return rec
}

func (s *DeleteArtisanSuite) noBuilds() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, "alice", "a1").Return(nil, nil)
}

func (s *DeleteArtisanSuite) TestDeletes() {
	s.noBuilds()
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanSuite) TestDeleteFails_Returns500() {
	s.noBuilds()
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanSuite) TestAlreadyGone_Returns204() {
	s.noBuilds()
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}

func (s *DeleteArtisanSuite) TestUsedByBuild_Returns409() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, "alice", "a1").Return([]string{"b1"}, nil)

	s.Equal(http.StatusConflict, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanSuite) TestCascade_Returns200WithDeletedBuilds() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, "alice", "a1").Return([]string{"b1"}, nil)
	s.builds.EXPECT().Get(mock.Anything, "alice", "b1").Return(&repository.Build{ID: "b1"}, nil)
	s.builds.EXPECT().Delete(mock.Anything, "b1").Return(nil)
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil)

	rec := s.serveQuery(s.ownerCtx(), "on_delete=cascade")

	s.Equal(http.StatusOK, rec.Code)
	var got api.CascadeDeleteResult
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Equal([]string{"b1"}, got.DeletedBuildIds)
}

func (s *DeleteArtisanSuite) TestUnknownOnDelete_Returns400() {
	s.Equal(http.StatusBadRequest, s.serveQuery(s.ownerCtx(), "on_delete=detach").Code)
}

type SetArtisanImageSuite struct {
	artisanHandlerSuite

	uploads *mocks.MockUploadCounter
}

func TestSetArtisanImageSuite(t *testing.T) {
	suite.Run(t, new(SetArtisanImageSuite))
}

func (s *SetArtisanImageSuite) SetupTest() {
	s.artisanHandlerSuite.SetupTest()
	s.uploads = mocks.NewMockUploadCounter(s.T())
}

func (s *SetArtisanImageSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	SetArtisanImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(rec, s.request(ctx, http.MethodPost, body, "artisanId", "a1"))
	return rec
}

const previousArtisanImageKey = repository.ArtisanImageKey("artisans/alice/a1/image/old-upload")

func newArtisanImageKey() any {
	return mock.MatchedBy(func(k repository.ArtisanImageKey) bool {
		return strings.HasPrefix(string(k), "artisans/alice/a1/image/") && k != previousArtisanImageKey
	})
}

func (s *SetArtisanImageSuite) TestReplacingImage_PresignsThenDeletesPreviousThenSetsPath() {
	reserved := expectUploadReserved(s.uploads)
	previous := previousArtisanImageKey
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &previous}, nil)
	presigned := s.images.EXPECT().
		PresignPut(mock.Anything, newArtisanImageKey(), "image/webp", int64(524288)).
		Return("https://example.com/put", nil).
		NotBefore(reserved)
	deleted := s.images.EXPECT().Delete(mock.Anything, previousArtisanImageKey).Return(nil).NotBefore(presigned)
	s.repo.EXPECT().SetImagePath(mock.Anything, "a1", newArtisanImageKey()).Return(nil).NotBefore(deleted)

	rec := s.serve(s.ownerCtx(), `{"content_type":"image/webp","size_bytes":524288}`)

	s.Equal(http.StatusCreated, rec.Code)
	var got api.ImageUpload
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Equal("https://example.com/put", got.UploadUrl)
}

func (s *SetArtisanImageSuite) TestNoPreviousImage_SetsPathWithoutDeleting() {
	expectUploadReserved(s.uploads)
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.images.EXPECT().PresignPut(mock.Anything, newArtisanImageKey(), "image/webp", int64(524288)).Return("https://example.com/put", nil)
	s.repo.EXPECT().SetImagePath(mock.Anything, "a1", newArtisanImageKey()).Return(nil)

	s.Equal(http.StatusCreated, s.serve(s.ownerCtx(), `{"content_type":"image/webp","size_bytes":524288}`).Code)
}

func (s *SetArtisanImageSuite) TestPresignFails_Returns500AndKeepsPreviousImage() {
	expectUploadReserved(s.uploads)
	previous := previousArtisanImageKey
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &previous}, nil)
	s.images.EXPECT().PresignPut(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", errors.New("presign failed"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx(), `{"content_type":"image/webp","size_bytes":524288}`).Code)
}

func (s *SetArtisanImageSuite) TestUnapprovedContentType_Returns400() {
	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), `{"content_type":"image/png","size_bytes":10}`).Code)
}

func (s *SetArtisanImageSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx(), `{"content_type":"image/webp","size_bytes":10}`).Code)
}

func (s *SetArtisanImageSuite) TestArtisanNotFound_Returns404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx(), `{"content_type":"image/webp","size_bytes":10}`).Code)
}

type DeleteArtisanImageSuite struct {
	artisanHandlerSuite
}

func TestDeleteArtisanImageSuite(t *testing.T) {
	suite.Run(t, new(DeleteArtisanImageSuite))
}

func (s *DeleteArtisanImageSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	DeleteArtisanImage(s.repo, s.images)(rec, s.request(ctx, http.MethodDelete, "", "artisanId", "a1"))
	return rec
}

func (s *DeleteArtisanImageSuite) TestDeletesObjectThenClearsPath() {
	key := previousArtisanImageKey
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().ClearImagePath(mock.Anything, "a1").Return(&key, nil).NotBefore(deleted)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanImageSuite) TestNoImage_Returns204WithoutDeleting() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanImageSuite) TestObjectDeleteFails_Returns500AndKeepsPath() {
	key := previousArtisanImageKey
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	s.images.EXPECT().Delete(mock.Anything, key).Return(errors.New("s3 down"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteArtisanImageSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}
