package repoapi

import (
	"errors"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

func fullRepoArtisan() repository.Artisan {
	return repository.Artisan{
		UserID:   "alice",
		ID:       "a1",
		Maker:    "Rama Works",
		Name:     "Metropolis Enter",
		Colorway: strPtr("Midnight"),
		Size:     strPtr("2.25U"),
		Profile:  strPtr("Cherry/CYL"),
		Row:      strPtr("R3"),
		Material: strPtr("Aluminum"),
		Purchase: repository.ArtisanPurchase{
			Vendor:                strPtr("NovelKeys"),
			Price:                 floatPtr(10),
			OrderDate:             strPtr("2026-04-14"),
			DeliveryDate:          strPtr("2026-04-17"),
			EstimatedDeliveryDate: strPtr("2026-04-30"),
			OrderStatus:           strPtr("Delivered"),
		},
		Notes:      strPtr("anodized"),
		Visibility: repository.VisibilityPublic,
	}
}

type ArtisanToAPISuite struct {
	suite.Suite

	images     *mocks.MockArtisanImageStore
	keycapSets *mocks.MockKeycapSetRepository
	mapper     Artisan
}

func TestArtisanToAPISuite(t *testing.T) {
	suite.Run(t, new(ArtisanToAPISuite))
}

func (s *ArtisanToAPISuite) SetupTest() {
	s.images = mocks.NewMockArtisanImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.mapper = Artisan{Images: s.images, KeycapSetRepo: s.keycapSets}
}

func (s *ArtisanToAPISuite) TestFullRoundTrip_PreservesEveryField() {
	out, err := s.mapper.ToAPI(s.T().Context(), fullRepoArtisan(), true, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal(api.Artisan{
		Id:       "a1",
		Maker:    "Rama Works",
		Name:     "Metropolis Enter",
		Colorway: strPtr("Midnight"),
		Size:     strPtr("2.25U"),
		Profile:  strPtr("Cherry/CYL"),
		Row:      strPtr("R3"),
		Material: strPtr("Aluminum"),
		Purchase: &api.Purchase{
			Vendor:                strPtr("NovelKeys"),
			Price:                 floatPtr(10),
			Currency:              strPtr("USD"),
			OrderDate:             &openapi_types.Date{Time: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC)},
			DeliveryDate:          &openapi_types.Date{Time: time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)},
			EstimatedDeliveryDate: &openapi_types.Date{Time: time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)},
			OrderStatus:           strPtr("Delivered"),
		},
		Available:  true,
		Notes:      strPtr("anodized"),
		Visibility: new(api.VisibilityPublic),
	}, out)
}

func (s *ArtisanToAPISuite) TestNonOwnerWithoutShowPriceToOthers_OmitsPriceAndVisibility() {
	out, err := s.mapper.ToAPI(s.T().Context(), fullRepoArtisan(), false, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{})
	s.Require().NoError(err)

	s.Nil(out.Visibility)
	s.Require().NotNil(out.Purchase)
	s.Nil(out.Purchase.Price)
	s.Nil(out.Purchase.Currency)
	s.Equal(strPtr("NovelKeys"), out.Purchase.Vendor)
}

func (s *ArtisanToAPISuite) TestKeycapSet_Resolved() {
	a := fullRepoArtisan()
	a.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Metropolis R2", Profile: strPtr("Cherry/CYL")}, nil)

	out, err := s.mapper.ToAPI(s.T().Context(), a, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Metropolis R2", Profile: strPtr("Cherry/CYL")}, out.KeycapSet)
}

func (s *ArtisanToAPISuite) TestKeycapSetDeleted_Omitted() {
	a := fullRepoArtisan()
	a.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	out, err := s.mapper.ToAPI(s.T().Context(), a, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Nil(out.KeycapSet)
}

func (s *ArtisanToAPISuite) TestKeycapSetReadError_Propagates() {
	a := fullRepoArtisan()
	a.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	_, err := s.mapper.ToAPI(s.T().Context(), a, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Require().Error(err)
}

func (s *ArtisanToAPISuite) TestApprovedImage_Signed() {
	a := fullRepoArtisan()
	key := repository.ArtisanImageKey("artisans/alice/a1/image/up1")
	a.ImagePath = &key
	a.ImageStatus = repository.ImageStatusApproved
	s.images.EXPECT().GetURL(mock.Anything, key, true).Return("https://example.com/a1", nil)

	out, err := s.mapper.ToAPI(s.T().Context(), a, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().NotNil(out.Image)
	s.Equal("https://example.com/a1", *out.Image.Url)
}

func (s *ArtisanToAPISuite) TestRejectedImage_OwnerSeesReasonWithoutURL() {
	a := fullRepoArtisan()
	key := repository.ArtisanImageKey("artisans/alice/a1/image/up1")
	a.ImagePath = &key
	a.ImageStatus = repository.ImageStatusRejected
	a.ImageRejectionReason = strPtr("Explicit")

	owner, err := s.mapper.ToAPI(s.T().Context(), a, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)
	s.Equal(&api.Image{Status: new(api.ImageStatusRejected), RejectionReason: strPtr("Explicit")}, owner.Image)

	other, err := s.mapper.ToAPI(s.T().Context(), a, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)
	s.Nil(other.Image)
}

func (s *ArtisanToAPISuite) TestSignFails_ReturnsError() {
	a := fullRepoArtisan()
	key := repository.ArtisanImageKey("artisans/alice/a1/image/up1")
	a.ImagePath = &key
	a.ImageStatus = repository.ImageStatusApproved
	s.images.EXPECT().GetURL(mock.Anything, key, true).Return("", errors.New("no key"))

	_, err := s.mapper.ToAPI(s.T().Context(), a, false, repository.ProfilePreferences{}, availability.Usage{})

	s.Require().Error(err)
}

func (s *ArtisanToAPISuite) TestMalformedStoredDate_ReturnsError() {
	a := fullRepoArtisan()
	a.Purchase.OrderDate = strPtr("04/14/2026")

	_, err := s.mapper.ToAPI(s.T().Context(), a, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Require().Error(err)
}

func (s *ArtisanToAPISuite) TestStripPrices_ClearsPriceKeepsRest() {
	out, err := s.mapper.ToAPI(s.T().Context(), fullRepoArtisan(), true, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{})
	s.Require().NoError(err)

	s.mapper.StripPrices(&out)

	s.Require().NotNil(out.Purchase)
	s.Nil(out.Purchase.Price)
	s.Nil(out.Purchase.Currency)
	s.Equal(strPtr("NovelKeys"), out.Purchase.Vendor)
}

type ArtisanToRepoSuite struct {
	suite.Suite
}

func TestArtisanToRepoSuite(t *testing.T) {
	suite.Run(t, new(ArtisanToRepoSuite))
}

func (s *ArtisanToRepoSuite) TestMapsEveryField() {
	in := api.ArtisanInput{
		Maker:       "Rama Works",
		Name:        "Metropolis Enter",
		Colorway:    strPtr("Midnight"),
		Size:        strPtr("2.25U"),
		Profile:     strPtr("Cherry/CYL"),
		Row:         strPtr("R3"),
		Material:    strPtr("Aluminum"),
		KeycapSetId: strPtr("ks1"),
		Purchase: &api.PurchaseInput{
			Vendor:    strPtr("NovelKeys"),
			Price:     floatPtr(10),
			OrderDate: &openapi_types.Date{Time: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC)},
		},
		Notes:      strPtr("anodized"),
		Visibility: api.VisibilityPublic,
	}

	s.Equal(repository.Artisan{
		Maker:       "Rama Works",
		Name:        "Metropolis Enter",
		Colorway:    strPtr("Midnight"),
		Size:        strPtr("2.25U"),
		Profile:     strPtr("Cherry/CYL"),
		Row:         strPtr("R3"),
		Material:    strPtr("Aluminum"),
		KeycapSetID: strPtr("ks1"),
		Purchase: repository.ArtisanPurchase{
			Vendor:    strPtr("NovelKeys"),
			Price:     floatPtr(10),
			OrderDate: strPtr("2026-04-14"),
		},
		Notes:      strPtr("anodized"),
		Visibility: repository.VisibilityPublic,
	}, Artisan{}.ToRepo(in))
}
