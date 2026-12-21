package repomcp

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type SwitchToMCPSuite struct {
	suite.Suite
}

func TestSwitchToMCPSuite(t *testing.T) {
	suite.Run(t, new(SwitchToMCPSuite))
}

func (s *SwitchToMCPSuite) TestMapsAllFields() {
	manufacturer := "Gateron"
	pins := 5
	lubed := true
	stem := "POM"
	actuation := 50.0
	springMaterial := "steel"
	vendor := "Divinikey"
	price := 65.0
	orderDate := "2026-01-15"
	deliveryDate := "2026-01-22"
	estimatedDeliveryDate := "2026-03-31"
	status := "Delivered"
	quantity := 90
	notes := "smooth"

	sw := repository.Switch{
		ID:           "sw-1",
		Brand:        "Gateron",
		Manufacturer: &manufacturer,
		Name:         "Oil King",
		Type:         "linear",
		Pins:         &pins,
		FactoryLubed: &lubed,
		Material:     repository.SwitchMaterial{Stem: &stem},
		Force:        repository.SwitchForce{Actuation: &actuation},
		Spring:       repository.SwitchSpring{Material: &springMaterial},
		Purchases: repository.BulkPurchases{{
			Vendor: &vendor, Price: &price,
			OrderDate: &orderDate, DeliveryDate: &deliveryDate, EstimatedDeliveryDate: &estimatedDeliveryDate, OrderStatus: &status,
			Quantity: quantity,
		}},
		Notes:      &notes,
		Visibility: repository.VisibilityPublic,
	}

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), sw, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal("sw-1", out.ID)
	s.Require().NotNil(out.Manufacturer)
	s.Equal("Gateron", *out.Manufacturer)
	s.Require().NotNil(out.Pins)
	s.Equal(5, *out.Pins)
	s.Require().NotNil(out.FactoryLubed)
	s.True(*out.FactoryLubed)
	s.Require().NotNil(out.Material)
	s.Equal("POM", *out.Material.Stem)
	s.Require().NotNil(out.Force)
	s.InDelta(50.0, *out.Force.Actuation, 0.001)
	s.Require().NotNil(out.Spring)
	s.Equal("steel", *out.Spring.Material)
	s.Require().Len(out.Purchases, 1)
	s.Equal(90, out.Purchases[0].Quantity)
	s.Require().NotNil(out.Purchases[0].OrderDate)
	s.Equal("2026-01-15", *out.Purchases[0].OrderDate)
	s.Require().NotNil(out.Purchases[0].DeliveryDate)
	s.Equal("2026-01-22", *out.Purchases[0].DeliveryDate)
	s.Require().NotNil(out.Purchases[0].EstimatedDeliveryDate)
	s.Equal("2026-03-31", *out.Purchases[0].EstimatedDeliveryDate)
	s.Require().NotNil(out.Purchases[0].OrderStatus)
	s.Equal("Delivered", *out.Purchases[0].OrderStatus)
	s.Require().NotNil(out.Notes)
	s.Equal("smooth", *out.Notes)
	s.Require().NotNil(out.Visibility)
	s.Equal("public", *out.Visibility)
}

func (s *SwitchToMCPSuite) TestNonOwner_OmitsVisibility() {
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{ID: "sw-1", Visibility: repository.VisibilityPublic}, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Nil(out.Visibility)
}

func (s *SwitchToMCPSuite) TestEmptyGroups_CollapseToNil() {
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{ID: "sw-1", Visibility: repository.VisibilityPrivate}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Nil(out.Material)
	s.Nil(out.Force)
	s.Nil(out.Spring)
	s.Nil(out.Mods)
	s.Nil(out.Purchases)
	s.Nil(out.FactoryLubed)
	s.Nil(out.Manufacturer)
	s.Nil(out.Pins)
	s.Nil(out.Notes)
}

func (s *SwitchToMCPSuite) TestPartiallySetGroup_IsRetained() {
	bottomOut := 62.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		Force: repository.SwitchForce{BottomOut: &bottomOut},
	}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().NotNil(out.Force)
	s.Require().NotNil(out.Force.BottomOut)
	s.InDelta(62.0, *out.Force.BottomOut, 0.001)
	s.Nil(out.Force.Actuation)
}

func (s *SwitchToMCPSuite) TestOnlySpringLengthSet_SpringRetained() {
	length := 18.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		Spring: repository.SwitchSpring{Length: &length},
	}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().NotNil(out.Spring)
	s.Require().NotNil(out.Spring.Length)
	s.InDelta(18.0, *out.Spring.Length, 0.001)
}

func (s *SwitchToMCPSuite) TestRecordedZero_SurvivesRoundTrip() {
	pins := 0
	price := 0.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		Pins:      &pins,
		Purchases: repository.BulkPurchases{{Price: &price, Quantity: 1}},
	}, true, repository.ProfilePreferences{Currency: "USD"}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().NotNil(out.Pins)
	s.Zero(*out.Pins)
	s.Require().Len(out.Purchases, 1)
	s.Require().NotNil(out.Purchases[0].Price)
	s.Zero(*out.Purchases[0].Price)

	raw, err := json.Marshal(out)
	s.Require().NoError(err)
	s.JSONEq(
		`{"id":"","brand":"","name":"","type":"","pins":0,"purchases":[{"price":0,"currency":"USD","quantity":1}],"total_quantity":1,"available_quantity":0,"total_cost":0,"currency":"USD","visibility":"","has_image":false}`,
		string(raw),
	)
}

func (s *SwitchToMCPSuite) TestNoImagePath_HasImageFalse() {
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.False(out.HasImage)
}

func (s *SwitchToMCPSuite) TestApprovedImage_Signed() {
	key := repository.SwitchImageKey("switches/u/sw-1/image/up1")
	images := mocks.NewMockSwitchImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, key, false).Return("https://img/sw-1", nil)

	out, err := Switch{Images: images}.ToMCP(s.T().Context(), repository.Switch{ImagePath: &key}, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.True(out.HasImage)
	s.Equal(new("https://img/sw-1"), out.ImageURL)
}

func (s *SwitchToMCPSuite) TestPublicSwitch_ImageGetsPublicURL() {
	key := repository.SwitchImageKey("switches/u/sw-1/image/up1")
	images := mocks.NewMockSwitchImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, key, true).Return("https://img/public/sw-1", nil)

	out, err := Switch{Images: images}.ToMCP(s.T().Context(), repository.Switch{ImagePath: &key, Visibility: repository.VisibilityPublic}, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal(new("https://img/public/sw-1"), out.ImageURL)
}

func (s *SwitchToMCPSuite) TestPendingImage_NotSigned() {
	key := repository.SwitchImageKey("switches/u/sw-1/image/up1")

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{ImagePath: &key, ImageStatus: repository.ImageStatusPending}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.True(out.HasImage)
	s.Nil(out.ImageURL)
}

func (s *SwitchToMCPSuite) TestSignError_Returned() {
	key := repository.SwitchImageKey("switches/u/sw-1/image/up1")
	images := mocks.NewMockSwitchImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, key, false).Return("", errors.New("boom"))

	_, err := Switch{Images: images}.ToMCP(s.T().Context(), repository.Switch{ImagePath: &key}, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Error(err)
}

func (s *SwitchToMCPSuite) TestNonOwnerShowPriceToOthersFalse_OmitsPriceKeepsRestOfPurchase() {
	vendor := "Divinikey"
	status := "Delivered"
	price := 65.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		ID:         "sw-1",
		Purchases:  repository.BulkPurchases{{Vendor: &vendor, OrderStatus: &status, Price: &price}},
		Visibility: repository.VisibilityPublic,
	}, false, repository.ProfilePreferences{ShowPriceToOthers: false}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().Len(out.Purchases, 1)
	s.Nil(out.Purchases[0].Price)
	s.Equal(&vendor, out.Purchases[0].Vendor)
	s.Equal(&status, out.Purchases[0].OrderStatus)
	s.Nil(out.Purchases[0].Currency)
}

func (s *SwitchToMCPSuite) TestNonOwnerShowPriceToOthersTrue_IncludesPrice() {
	price := 65.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		ID:         "sw-1",
		Purchases:  repository.BulkPurchases{{Price: &price}},
		Visibility: repository.VisibilityPublic,
	}, false, repository.ProfilePreferences{Currency: "EUR", ShowPriceToOthers: true}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().Len(out.Purchases, 1)
	s.Require().NotNil(out.Purchases[0].Price)
	s.InDelta(price, *out.Purchases[0].Price, 0.0001)
	s.Require().NotNil(out.Purchases[0].Currency)
	s.Equal("EUR", *out.Purchases[0].Currency)
}

func (s *SwitchToMCPSuite) TestOwner_AlwaysIncludesPriceRegardlessOfShowPriceToMe() {
	price := 65.0

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		ID:         "sw-1",
		Purchases:  repository.BulkPurchases{{Price: &price}},
		Visibility: repository.VisibilityPublic,
	}, true, repository.ProfilePreferences{Currency: "EUR", ShowPriceToMe: false}, availability.Usage{})
	s.Require().NoError(err)

	s.Require().Len(out.Purchases, 1)
	s.Require().NotNil(out.Purchases[0].Price)
	s.InDelta(price, *out.Purchases[0].Price, 0.0001)
	s.Require().NotNil(out.Purchases[0].Currency)
	s.Equal("EUR", *out.Purchases[0].Currency)
}

type SwitchToMCPSummarySuite struct {
	suite.Suite
}

func TestSwitchToMCPSummarySuite(t *testing.T) {
	suite.Run(t, new(SwitchToMCPSummarySuite))
}

func (s *SwitchToMCPSummarySuite) TestMapsSummaryFields() {
	notes := "should not appear"
	orderStatus := "Delivered"

	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:        "sw-1",
		Brand:     "Gateron",
		Name:      "Oil King",
		Type:      "linear",
		Notes:     &notes,
		Purchases: repository.BulkPurchases{{OrderStatus: &orderStatus}},
	}, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Equal("sw-1", out.ID)
	s.Equal("Gateron", out.Brand)
	s.Equal("Oil King", out.Name)
	s.Equal("linear", out.Type)
	s.Equal(&orderStatus, out.OrderStatus)
	s.False(out.HasImage)
}

func (s *SwitchToMCPSummarySuite) TestImagePathSet_HasImageTrue() {
	key := repository.SwitchImageKey("switches/u/sw-1/image/up1")

	out := Switch{}.ToMCPSummary(repository.Switch{ImagePath: &key}, true, repository.ProfilePreferences{}, availability.Usage{})

	s.True(out.HasImage)
}

func (s *SwitchToMCPSummarySuite) TestOwnerShowPriceToMeTrue_IncludesPrice() {
	price := 8.50

	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:        "sw-1",
		Purchases: repository.BulkPurchases{{Price: &price}},
	}, true, repository.ProfilePreferences{Currency: "EUR", ShowPriceToMe: true}, availability.Usage{})

	s.Require().NotNil(out.Price)
	s.InDelta(price, *out.Price, 0.0001)
	s.Require().NotNil(out.Currency)
	s.Equal("EUR", *out.Currency)
}

func (s *SwitchToMCPSummarySuite) TestOwnerShowPriceToMeFalse_OmitsPrice() {
	price := 8.50

	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:        "sw-1",
		Purchases: repository.BulkPurchases{{Price: &price}},
	}, true, repository.ProfilePreferences{ShowPriceToMe: false}, availability.Usage{})

	s.Nil(out.Price)
	s.Nil(out.Currency)
}

func (s *SwitchToMCPSummarySuite) TestNonOwnerShowPriceToOthersFalse_OmitsPrice() {
	price := 8.50

	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:        "sw-1",
		Purchases: repository.BulkPurchases{{Price: &price}},
	}, false, repository.ProfilePreferences{ShowPriceToOthers: false}, availability.Usage{})

	s.Nil(out.Price)
	s.Nil(out.Currency)
}

func (s *SwitchToMCPSummarySuite) TestNonOwnerShowPriceToOthersTrue_IncludesPrice() {
	price := 8.50

	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:        "sw-1",
		Purchases: repository.BulkPurchases{{Price: &price}},
	}, false, repository.ProfilePreferences{Currency: "EUR", ShowPriceToOthers: true}, availability.Usage{})

	s.Require().NotNil(out.Price)
	s.InDelta(price, *out.Price, 0.0001)
	s.Require().NotNil(out.Currency)
	s.Equal("EUR", *out.Currency)
}

type SwitchFromMCPSuite struct {
	suite.Suite
}

func TestSwitchFromMCPSuite(t *testing.T) {
	suite.Run(t, new(SwitchFromMCPSuite))
}

func (s *SwitchFromMCPSuite) TestMapsAllFields() {
	stem := "POM"
	actuation := 50.0
	springLength := 22.0
	vendor := "Divinikey"
	price := 0.0
	orderDate := "2026-01-15"
	deliveryDate := "2026-01-22"
	estimatedDeliveryDate := "2026-03-31"
	status := "Delivered"

	out := Switch{}.FromMCP(schema.SwitchInput{
		Brand:    "Gateron",
		Name:     "Oil King",
		Type:     "linear",
		Material: &schema.SwitchMaterial{Stem: &stem},
		Force:    &schema.SwitchForce{Actuation: &actuation},
		Spring:   &schema.SwitchSpring{Length: &springLength},
		Purchases: []schema.SwitchPurchaseInput{{
			Vendor: &vendor, Price: &price,
			OrderDate: &orderDate, DeliveryDate: &deliveryDate, EstimatedDeliveryDate: &estimatedDeliveryDate, OrderStatus: &status,
		}},
		Visibility: "public",
	})

	s.Equal("Gateron", out.Brand)
	s.Equal(repository.VisibilityPublic, out.Visibility)
	s.Require().NotNil(out.Material.Stem)
	s.Equal("POM", *out.Material.Stem)
	s.Require().NotNil(out.Force.Actuation)
	s.InDelta(50.0, *out.Force.Actuation, 0.001)
	s.Require().NotNil(out.Spring.Length)
	s.InDelta(22.0, *out.Spring.Length, 0.001)
	s.Require().NotNil(out.Purchases[0].Price)
	s.Zero(*out.Purchases[0].Price, "a recorded zero price must survive the inbound mapping too")
	s.Require().NotNil(out.Purchases[0].OrderDate)
	s.Equal("2026-01-15", *out.Purchases[0].OrderDate)
	s.Require().NotNil(out.Purchases[0].DeliveryDate)
	s.Equal("2026-01-22", *out.Purchases[0].DeliveryDate)
	s.Require().NotNil(out.Purchases[0].EstimatedDeliveryDate)
	s.Equal("2026-03-31", *out.Purchases[0].EstimatedDeliveryDate)
	s.Require().NotNil(out.Purchases[0].OrderStatus)
	s.Equal("Delivered", *out.Purchases[0].OrderStatus)
}

func (s *SwitchFromMCPSuite) TestLeavesIdentityUnset() {
	out := Switch{}.FromMCP(schema.SwitchInput{Brand: "B", Name: "N", Type: "linear", Visibility: "private"})

	s.Empty(out.ID)
	s.Empty(out.UserID)
}

func (s *SwitchFromMCPSuite) TestNilGroups_MapToZeroValues() {
	out := Switch{}.FromMCP(schema.SwitchInput{Brand: "B", Name: "N", Type: "linear", Visibility: "private"})

	s.Nil(out.Material.Stem)
	s.Nil(out.Force.Actuation)
	s.Nil(out.Spring.Material)
	s.Equal(repository.SwitchMods{}, out.Mods)
	s.Nil(out.Purchases)
}

func (s *SwitchToMCPSummarySuite) TestOwner_IncludesVisibility() {
	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:         "sw-1",
		Visibility: repository.VisibilityPrivate,
	}, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Require().NotNil(out.Visibility)
	s.Equal("private", *out.Visibility)
}

func (s *SwitchToMCPSummarySuite) TestNonOwner_OmitsVisibility() {
	out := Switch{}.ToMCPSummary(repository.Switch{
		ID:         "sw-1",
		Visibility: repository.VisibilityPublic,
	}, false, repository.ProfilePreferences{ShowPriceToOthers: true}, availability.Usage{})

	s.Nil(out.Visibility)
}

func (s *SwitchToMCPSummarySuite) TestSeveralPurchases_AggregatesStatusAndPrice() {
	out := Switch{}.ToMCPSummary(repository.Switch{
		ID: "sw-1",
		Purchases: repository.BulkPurchases{
			{OrderStatus: new("Delivered"), Price: new(36.0)},
			{OrderStatus: new("Ordered"), Price: new(54.0)},
		},
	}, true, repository.ProfilePreferences{ShowPriceToMe: true}, availability.Usage{})

	s.Equal(new("Ordered"), out.OrderStatus)
	s.Equal(new(90.0), out.Price)
}

func (s *SwitchToMCPSuite) TestSeveralPurchases_MapsEachAndTotalsQuantity() {
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{
		ID:        "sw-1",
		Purchases: repository.BulkPurchases{{Vendor: new("CannonKeys"), Quantity: 70}, {Vendor: new("Divinikey"), Quantity: 35}},
	}, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal([]schema.SwitchPurchase{{Vendor: new("CannonKeys"), Quantity: 70}, {Vendor: new("Divinikey"), Quantity: 35}}, out.Purchases)
	s.Equal(new(105), out.TotalQuantity)
}

func (s *SwitchFromMCPSuite) TestSeveralPurchases_MapsEach() {
	out := Switch{}.FromMCP(schema.SwitchInput{
		Brand: "B", Name: "N", Type: "linear", Visibility: "private",
		Purchases: []schema.SwitchPurchaseInput{{Vendor: new("CannonKeys"), Quantity: 70}, {Vendor: new("Divinikey"), Quantity: 35}},
	})

	s.Equal(repository.BulkPurchases{{Vendor: new("CannonKeys"), Quantity: 70}, {Vendor: new("Divinikey"), Quantity: 35}}, out.Purchases)
}

func (s *SwitchFromMCPSuite) TestMods_RoundTrip() {
	brand, filmMaterial, thickness := "Deskeys", "PC", 0.125
	stemName, stemMaterial, stemLube := "Halo", "POM", "Tribosys 3203"
	springName, springMaterial, springLube := "TX 62g", "Gold-Plated", "Krytox GPL 105"
	length, actuation, bottomOut := 22.0, 45.0, 62.0
	mods := &schema.SwitchMods{
		Film: &schema.SwitchFilm{Brand: &brand, Material: &filmMaterial, Thickness: &thickness},
		Stem: &schema.SwitchStemMod{Name: &stemName, Material: &stemMaterial, Lube: &stemLube},
		Spring: &schema.SwitchSpringMod{
			Name: &springName, Material: &springMaterial, Length: &length,
			Actuation: &actuation, BottomOut: &bottomOut, Lube: &springLube,
		},
	}

	sw := Switch{}.FromMCP(schema.SwitchInput{Brand: "B", Name: "N", Type: "Linear", Visibility: "private", Mods: mods})
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), sw, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal(mods, out.Mods)
}

func (s *SwitchFromMCPSuite) TestEmptyMods_MapToZeroValue() {
	for name, mods := range map[string]*schema.SwitchMods{
		"empty mods": {},
		"empty stem": {Stem: &schema.SwitchStemMod{}},
	} {
		out := Switch{}.FromMCP(schema.SwitchInput{Brand: "B", Name: "N", Type: "Linear", Visibility: "private", Mods: mods})

		s.Equal(repository.SwitchMods{}, out.Mods, name)
	}
}

func (s *SwitchToMCPSuite) TestOneModSet_OmitsTheOtherMods() {
	lube := "Krytox 205g0"
	sw := repository.Switch{
		ID: "sw-1", Visibility: repository.VisibilityPrivate,
		Mods: repository.SwitchMods{Stem: repository.SwitchStemMod{Lube: &lube}},
	}

	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), sw, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)

	s.Equal(&schema.SwitchMods{Stem: &schema.SwitchStemMod{Lube: &lube}}, out.Mods)
}
