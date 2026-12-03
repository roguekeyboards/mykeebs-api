package repomcp

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ArtisanMCPSuite struct {
	suite.Suite
}

func TestArtisanMCPSuite(t *testing.T) {
	suite.Run(t, new(ArtisanMCPSuite))
}

func artisanFixture() repository.Artisan {
	path := repository.ArtisanImageKey("artisans/alice/a-1/image/up-1")
	return repository.Artisan{
		ID:          "a-1",
		Maker:       "Rama Works",
		Name:        "Metropolis Enter",
		Colorway:    new("Midnight"),
		Size:        new("2.25U"),
		Profile:     new("Cherry/CYL"),
		Row:         new("R3"),
		Material:    new("Aluminum"),
		KeycapSetID: new("ks-1"),
		Purchase:    repository.ArtisanPurchase{Vendor: new("NovelKeys"), Price: new(10.0), OrderStatus: new("Delivered")},
		Notes:       new("anodized"),
		Visibility:  repository.VisibilityPublic,
		ImagePath:   &path,
		ImageStatus: repository.ImageStatusPending,
	}
}

func (s *ArtisanMCPSuite) TestToMCP_MapsAllFields() {
	s.Equal(schema.Artisan{
		ID:          "a-1",
		Maker:       "Rama Works",
		Name:        "Metropolis Enter",
		Colorway:    new("Midnight"),
		Size:        new("2.25U"),
		Profile:     new("Cherry/CYL"),
		Row:         new("R3"),
		Material:    new("Aluminum"),
		KeycapSetID: new("ks-1"),
		Purchase:    &schema.ArtisanPurchase{Vendor: new("NovelKeys"), Price: new(10.0), Currency: new("USD"), OrderStatus: new("Delivered")},
		Notes:       new("anodized"),
		Visibility:  new("public"),
		Available:   true,
		HasImage:    true,
		ImageStatus: new("pending"),
	}, Artisan{}.ToMCP(artisanFixture(), true, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{}))
}

func (s *ArtisanMCPSuite) TestToMCP_NonOwner_HidesPendingImagePriceAndVisibility() {
	out := Artisan{}.ToMCP(artisanFixture(), false, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{})

	s.Nil(out.Visibility)
	s.False(out.HasImage)
	s.Nil(out.ImageStatus)
	s.Equal(&schema.ArtisanPurchase{Vendor: new("NovelKeys"), OrderStatus: new("Delivered")}, out.Purchase)
}

func (s *ArtisanMCPSuite) TestToMCPSummary_PriceFollowsShowPriceToMe() {
	a := artisanFixture()

	s.Nil(Artisan{}.ToMCPSummary(a, true, repository.ProfilePreferences{}, availability.Usage{}).Price)
	s.Equal(new(10.0), Artisan{}.ToMCPSummary(a, true, repository.ProfilePreferences{ShowPriceToMe: true}, availability.Usage{}).Price)
}

func (s *ArtisanMCPSuite) TestFromMCP_MapsAllFields() {
	in := schema.ArtisanInput{
		Maker: "Rama Works", Name: "Metropolis Enter", Colorway: new("Midnight"), Size: new("2.25U"),
		Profile: new("Cherry/CYL"), Row: new("R3"), Material: new("Aluminum"), KeycapSetID: new("ks-1"),
		Notes: new("n"), Visibility: "private",
		Purchase: &schema.ArtisanPurchaseInput{Vendor: new("NovelKeys"), Price: new(10.0), OrderDate: new("2026-04-14")},
	}

	s.Equal(repository.Artisan{
		Maker: "Rama Works", Name: "Metropolis Enter", Colorway: new("Midnight"), Size: new("2.25U"),
		Profile: new("Cherry/CYL"), Row: new("R3"), Material: new("Aluminum"), KeycapSetID: new("ks-1"),
		Notes: new("n"), Visibility: repository.VisibilityPrivate,
		Purchase: repository.ArtisanPurchase{Vendor: new("NovelKeys"), Price: new(10.0), OrderDate: new("2026-04-14")},
	}, Artisan{}.FromMCP(in))
}
