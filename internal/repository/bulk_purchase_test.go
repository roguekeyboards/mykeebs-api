package repository_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type BulkPurchasesSuite struct {
	suite.Suite
}

func TestBulkPurchasesSuite(t *testing.T) {
	suite.Run(t, new(BulkPurchasesSuite))
}

func (s *BulkPurchasesSuite) TestTotalQuantity_SumsNonCancelled() {
	ps := repository.BulkPurchases{{Quantity: 70}, {Quantity: 10, OrderStatus: new("Cancelled")}, {Quantity: 35}}

	s.Equal(new(105), ps.TotalQuantity())
}

func (s *BulkPurchasesSuite) TestTotalQuantity_NoneCounted_ReturnsNil() {
	s.Nil(repository.BulkPurchases{{Quantity: 10, OrderStatus: new("Cancelled")}}.TotalQuantity())
	s.Nil(repository.BulkPurchases(nil).TotalQuantity())
}

func (s *BulkPurchasesSuite) TestDeliveredQuantity_SumsOnlyDelivered() {
	ps := repository.BulkPurchases{
		{Quantity: 70, OrderStatus: new("Delivered")},
		{Quantity: 35, OrderStatus: new("Shipped")},
		{Quantity: 10},
		{Quantity: 20, OrderStatus: new("Delivered")},
	}

	s.Equal(90, ps.DeliveredQuantity())
}

func (s *BulkPurchasesSuite) TestTotalPrice_SumsKnownPricesRoundedToCents() {
	ps := repository.BulkPurchases{{Price: new(0.1)}, {Price: new(0.2)}, {}}

	s.Equal(new(0.3), ps.TotalPrice())
}

func (s *BulkPurchasesSuite) TestTotalPrice_NoneKnown_ReturnsNil() {
	s.Nil(repository.BulkPurchases{{Quantity: 1}}.TotalPrice())
}

func (s *BulkPurchasesSuite) TestUnitPrice_AveragesAcrossPricedPurchases() {
	ps := repository.BulkPurchases{
		{Price: new(36.0), Quantity: 90},
		{Price: new(54.0), Quantity: 90},
		{Price: new(100.0), Quantity: 10, OrderStatus: new("Cancelled")},
		{Quantity: 500},
	}

	got := ps.UnitPrice()

	s.Require().NotNil(got)
	s.InDelta(0.5, *got, 1e-9)
}

func (s *BulkPurchasesSuite) TestUnitPrice_NonePriced_ReturnsNil() {
	ps := repository.BulkPurchases{{Quantity: 90}, {Price: new(1.0), Quantity: 1, OrderStatus: new("Cancelled")}}

	s.Nil(ps.UnitPrice())
}

func (s *BulkPurchasesSuite) TestOrderStatus_LeastProgressedWins() {
	ps := repository.BulkPurchases{{OrderStatus: new("Delivered")}, {OrderStatus: new("Ordered")}, {OrderStatus: new("Cancelled")}}

	s.Equal(new("Ordered"), ps.OrderStatus())
}

func (s *BulkPurchasesSuite) TestOrderStatus_NoneSet_ReturnsNil() {
	s.Nil(repository.BulkPurchases{{}}.OrderStatus())
}

func (s *BulkPurchasesSuite) TestTotals_SkipCancelledPurchases() {
	ps := repository.BulkPurchases{
		{Price: new(35.0), Quantity: 70, OrderStatus: new("Delivered")},
		{Price: new(50.0), Quantity: 70, OrderStatus: new("Cancelled")},
	}

	s.Equal(new(70), ps.TotalQuantity())
	s.Equal(new(35.0), ps.TotalPrice())
	s.Require().NotNil(ps.UnitPrice())
	s.InDelta(0.5, *ps.UnitPrice(), 1e-9)
}

func (s *BulkPurchasesSuite) TestTotals_AllCancelled_ReturnNil() {
	ps := repository.BulkPurchases{{Price: new(50.0), Quantity: 70, OrderStatus: new("Cancelled")}}

	s.Nil(ps.TotalQuantity())
	s.Nil(ps.TotalPrice())
	s.Nil(ps.UnitPrice())
}
