package repomcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type DeskmatMCPSuite struct {
	suite.Suite

	keycapSets *mocks.MockKeycapSetRepository
}

func TestDeskmatMCPSuite(t *testing.T) {
	suite.Run(t, new(DeskmatMCPSuite))
}

func (s *DeskmatMCPSuite) SetupTest() {
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
}

func (s *DeskmatMCPSuite) toMCP(isOwner bool) schema.Deskmat {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks-1").Return(&repository.KeycapSet{ID: "ks-1"}, nil)
	out, err := Deskmat{KeycapSetRepo: s.keycapSets}.ToMCP(s.T().Context(), deskmatFixture(), isOwner, repository.ProfilePreferences{Currency: "USD"})
	s.Require().NoError(err)
	return out
}

func deskmatFixture() repository.Deskmat {
	return repository.Deskmat{
		ID:            "dm-1",
		UserID:        "alice",
		Brand:         "Omnitype",
		Name:          "Deskpad",
		WidthMM:       new(900.0),
		HeightMM:      new(400.0),
		ThicknessMM:   new(4.0),
		Material:      new("Rough"),
		StitchedEdges: new(true),
		KeycapSetID:   new("ks-1"),
		Purchase:      repository.DeskmatPurchase{Vendor: new("Omnitype"), Price: new(35.0), OrderStatus: new("Delivered")},
		Notes:         new("reversible"),
		Visibility:    repository.VisibilityPublic,
		Images: map[string]repository.DeskmatImageEntry{
			"pending": {Path: "deskmats/alice/dm-1/images/pending", Seq: 1, Status: repository.ImageStatusPending},
			"front":   {Path: "deskmats/alice/dm-1/images/front", Seq: 0},
		},
	}
}

func (s *DeskmatMCPSuite) TestToMCP_MapsAllFields() {
	s.Equal(schema.Deskmat{
		ID:            "dm-1",
		Brand:         "Omnitype",
		Name:          "Deskpad",
		WidthMM:       new(900.0),
		HeightMM:      new(400.0),
		ThicknessMM:   new(4.0),
		Material:      new("Rough"),
		StitchedEdges: new(true),
		KeycapSetID:   new("ks-1"),
		Purchase:      &schema.DeskmatPurchase{Vendor: new("Omnitype"), Price: new(35.0), Currency: new("USD"), OrderStatus: new("Delivered")},
		Notes:         new("reversible"),
		Visibility:    new("public"),
		HasImages:     true,
	}, s.toMCP(true))
}

func (s *DeskmatMCPSuite) TestToMCP_NonOwnerWithoutShowPriceToOthers_OmitsPriceAndVisibility() {
	out := s.toMCP(false)

	s.Nil(out.Visibility)
	s.Equal(&schema.DeskmatPurchase{Vendor: new("Omnitype"), OrderStatus: new("Delivered")}, out.Purchase)
}

func (s *DeskmatMCPSuite) TestToMCPSummary_PriceFollowsShowPriceToMe() {
	dm := deskmatFixture()

	s.Nil(Deskmat{}.ToMCPSummary(dm, true, repository.ProfilePreferences{}).Price)
	s.Equal(new(35.0), Deskmat{}.ToMCPSummary(dm, true, repository.ProfilePreferences{ShowPriceToMe: true}).Price)
}

func (s *DeskmatMCPSuite) TestImagesToMCP_NonOwnerSeesApprovedOnlyInOrder() {
	images := mocks.NewMockDeskmatImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, repository.DeskmatImageKey("deskmats/alice/dm-1/images/front"), true).Return("https://img/front", nil)

	other, err := Deskmat{Images: images}.ImagesToMCP(s.T().Context(), deskmatFixture(), false)
	s.Require().NoError(err)
	s.Equal([]schema.DeskmatImage{{ImageID: "front", URL: new("https://img/front")}}, other)

	owner, err := Deskmat{Images: images}.ImagesToMCP(s.T().Context(), deskmatFixture(), true)
	s.Require().NoError(err)
	s.Require().Len(owner, 2)
	s.Equal("front", owner[0].ImageID)
	s.Equal("pending", owner[1].ImageID)
	s.Nil(owner[1].URL)
	s.Equal(new("pending"), owner[1].Status)
}

func (s *DeskmatMCPSuite) TestFromMCP_MapsAllFields() {
	in := schema.DeskmatInput{
		Brand: "Omnitype", Name: "Deskpad", WidthMM: new(900.0), Material: new("Cork"), StitchedEdges: new(false),
		KeycapSetID: new("ks-1"), Notes: new("n"), Visibility: "private",
		Purchase: &schema.DeskmatPurchaseInput{Vendor: new("Omnitype"), Price: new(35.0), OrderDate: new("2026-10-01")},
	}

	s.Equal(repository.Deskmat{
		Brand: "Omnitype", Name: "Deskpad", WidthMM: new(900.0), Material: new("Cork"), StitchedEdges: new(false),
		KeycapSetID: new("ks-1"), Notes: new("n"), Visibility: repository.VisibilityPrivate,
		Purchase: repository.DeskmatPurchase{Vendor: new("Omnitype"), Price: new(35.0), OrderDate: new("2026-10-01")},
	}, Deskmat{}.FromMCP(in))
}
