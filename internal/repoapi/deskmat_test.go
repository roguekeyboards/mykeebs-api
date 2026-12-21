package repoapi

import (
	"errors"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

func fullRepoDeskmat() repository.Deskmat {
	return repository.Deskmat{
		UserID:        "alice",
		ID:            "dm1",
		Brand:         "Omnitype",
		Name:          "Rough Deskpad",
		WidthMM:       floatPtr(900),
		HeightMM:      floatPtr(400),
		ThicknessMM:   floatPtr(4),
		Material:      strPtr("Rough"),
		StitchedEdges: boolPtr(true),
		Purchase: repository.DeskmatPurchase{
			Vendor:                strPtr("Omnitype"),
			Price:                 floatPtr(35),
			OrderDate:             strPtr("2026-01-15"),
			DeliveryDate:          strPtr("2026-01-22"),
			EstimatedDeliveryDate: strPtr("2026-01-31"),
			OrderStatus:           strPtr("Delivered"),
		},
		Notes:      strPtr("reversible"),
		Visibility: repository.VisibilityPublic,
	}
}

type DeskmatToAPISuite struct {
	suite.Suite

	images     *mocks.MockDeskmatImageStore
	keycapSets *mocks.MockKeycapSetRepository
	mapper     Deskmat
}

func TestDeskmatToAPISuite(t *testing.T) {
	suite.Run(t, new(DeskmatToAPISuite))
}

func (s *DeskmatToAPISuite) SetupTest() {
	s.images = mocks.NewMockDeskmatImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.mapper = Deskmat{Images: s.images, KeycapSetRepo: s.keycapSets}
}

func (s *DeskmatToAPISuite) TestFullRoundTrip_PreservesEveryField() {
	dm := fullRepoDeskmat()

	out, err := s.mapper.ToAPI(s.T().Context(), dm, true, repository.ProfilePreferences{Currency: "USD"})
	s.Require().NoError(err)

	s.Equal(api.Deskmat{
		Id:            "dm1",
		Brand:         "Omnitype",
		Name:          "Rough Deskpad",
		WidthMm:       floatPtr(900),
		HeightMm:      floatPtr(400),
		ThicknessMm:   floatPtr(4),
		Material:      strPtr("Rough"),
		StitchedEdges: boolPtr(true),
		Purchase: &api.Purchase{
			Vendor:                strPtr("Omnitype"),
			Price:                 floatPtr(35),
			Currency:              strPtr("USD"),
			OrderDate:             &openapi_types.Date{Time: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)},
			DeliveryDate:          &openapi_types.Date{Time: time.Date(2026, 1, 22, 0, 0, 0, 0, time.UTC)},
			EstimatedDeliveryDate: &openapi_types.Date{Time: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)},
			OrderStatus:           strPtr("Delivered"),
		},
		Notes:      strPtr("reversible"),
		Visibility: new(api.VisibilityPublic),
	}, out)
}

func (s *DeskmatToAPISuite) TestNonOwnerWithoutShowPriceToOthers_OmitsPriceAndVisibility() {
	out, err := s.mapper.ToAPI(s.T().Context(), fullRepoDeskmat(), false, repository.ProfilePreferences{Currency: "USD"})
	s.Require().NoError(err)

	s.Nil(out.Visibility)
	s.Require().NotNil(out.Purchase)
	s.Nil(out.Purchase.Price)
	s.Nil(out.Purchase.Currency)
	s.Equal(strPtr("Omnitype"), out.Purchase.Vendor)
}

func (s *DeskmatToAPISuite) TestKeycapSet_Resolved() {
	dm := fullRepoDeskmat()
	dm.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Olivia", Profile: strPtr("Cherry")}, nil)

	out, err := s.mapper.ToAPI(s.T().Context(), dm, false, repository.ProfilePreferences{})
	s.Require().NoError(err)

	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Olivia", Profile: strPtr("Cherry")}, out.KeycapSet)
}

func (s *DeskmatToAPISuite) TestKeycapSetDeleted_Omitted() {
	dm := fullRepoDeskmat()
	dm.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	out, err := s.mapper.ToAPI(s.T().Context(), dm, true, repository.ProfilePreferences{})
	s.Require().NoError(err)

	s.Nil(out.KeycapSet)
}

func (s *DeskmatToAPISuite) TestKeycapSetReadError_Propagates() {
	dm := fullRepoDeskmat()
	dm.KeycapSetID = strPtr("ks1")
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	_, err := s.mapper.ToAPI(s.T().Context(), dm, true, repository.ProfilePreferences{})

	s.Require().Error(err)
}

func (s *DeskmatToAPISuite) TestImages_SignedInSeqOrder() {
	dm := fullRepoDeskmat()
	front := repository.DeskmatImageKey("deskmats/alice/dm1/images/front")
	back := repository.DeskmatImageKey("deskmats/alice/dm1/images/back")
	dm.Images = map[string]repository.DeskmatImageEntry{
		"back":  {Path: back, Seq: 1},
		"front": {Path: front, Seq: 0},
	}
	s.images.EXPECT().GetURL(mock.Anything, front, true).Return("https://example.com/front", nil)
	s.images.EXPECT().GetURL(mock.Anything, back, true).Return("https://example.com/back", nil)

	out, err := s.mapper.ToAPI(s.T().Context(), dm, true, repository.ProfilePreferences{})
	s.Require().NoError(err)

	s.Require().NotNil(out.Images)
	s.Require().Len(*out.Images, 2)
	s.Equal("front", (*out.Images)[0].ImageId)
	s.Equal("https://example.com/front", *(*out.Images)[0].Url)
	s.Equal("back", (*out.Images)[1].ImageId)
}

func (s *DeskmatToAPISuite) TestMalformedStoredDate_ReturnsError() {
	dm := fullRepoDeskmat()
	dm.Purchase.OrderDate = strPtr("01/15/2026")

	_, err := s.mapper.ToAPI(s.T().Context(), dm, true, repository.ProfilePreferences{})

	s.Require().Error(err)
}

func (s *DeskmatToAPISuite) TestStripPrices_ClearsPriceKeepsRest() {
	out, err := s.mapper.ToAPI(s.T().Context(), fullRepoDeskmat(), true, repository.ProfilePreferences{Currency: "USD"})
	s.Require().NoError(err)

	s.mapper.StripPrices(&out)

	s.Require().NotNil(out.Purchase)
	s.Nil(out.Purchase.Price)
	s.Nil(out.Purchase.Currency)
	s.Equal(strPtr("Omnitype"), out.Purchase.Vendor)
}

type DeskmatToRepoSuite struct {
	suite.Suite
}

func TestDeskmatToRepoSuite(t *testing.T) {
	suite.Run(t, new(DeskmatToRepoSuite))
}

func (s *DeskmatToRepoSuite) TestMapsEveryField() {
	in := api.DeskmatInput{
		Brand:         "Omnitype",
		Name:          "Rough Deskpad",
		WidthMm:       floatPtr(900),
		HeightMm:      floatPtr(400),
		ThicknessMm:   floatPtr(4),
		Material:      strPtr("Rough"),
		StitchedEdges: boolPtr(true),
		KeycapSetId:   strPtr("ks1"),
		Purchase: &api.PurchaseInput{
			Vendor:    strPtr("Omnitype"),
			Price:     floatPtr(35),
			OrderDate: &openapi_types.Date{Time: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)},
		},
		Notes:      strPtr("reversible"),
		Visibility: api.VisibilityPublic,
	}

	s.Equal(repository.Deskmat{
		Brand:         "Omnitype",
		Name:          "Rough Deskpad",
		WidthMM:       floatPtr(900),
		HeightMM:      floatPtr(400),
		ThicknessMM:   floatPtr(4),
		Material:      strPtr("Rough"),
		StitchedEdges: boolPtr(true),
		KeycapSetID:   strPtr("ks1"),
		Purchase: repository.DeskmatPurchase{
			Vendor:    strPtr("Omnitype"),
			Price:     floatPtr(35),
			OrderDate: strPtr("2026-01-15"),
		},
		Notes:      strPtr("reversible"),
		Visibility: repository.VisibilityPublic,
	}, Deskmat{}.ToRepo(in))
}
