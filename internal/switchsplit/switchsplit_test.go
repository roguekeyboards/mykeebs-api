package switchsplit_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

type SplitSuite struct {
	suite.Suite
	ctx    context.Context
	repo   *mocks.MockSwitchRepository
	images *mocks.MockSwitchImageStore
	syncer *ipmocks.MockSyncer
}

func TestSplitSuite(t *testing.T) {
	suite.Run(t, new(SplitSuite))
}

func (s *SplitSuite) SetupTest() {
	s.ctx = apictx.WithUserID(s.T().Context(), "alice")
	s.repo = mocks.NewMockSwitchRepository(s.T())
	s.images = mocks.NewMockSwitchImageStore(s.T())
	s.syncer = ipmocks.NewMockSyncer(s.T())
}

func delivered(quantity int, price float64) repository.BulkPurchase {
	return repository.BulkPurchase{
		Vendor:      new("Amazon"),
		Price:       new(price),
		OrderDate:   new("2026-01-15"),
		OrderStatus: new("Delivered"),
		Quantity:    quantity,
	}
}

func lubed() repository.SwitchMods {
	return repository.SwitchMods{Stem: repository.SwitchStemMod{Lube: new("Krytox 205g0")}}
}

func (s *SplitSuite) withSwitch(sw repository.Switch) {
	sw.ID = "sw1"
	s.repo.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&sw, nil)
}

func (s *SplitSuite) split(req switchsplit.Request) (*repository.Switch, []switchsplit.FieldError, error) {
	return switchsplit.Split(s.ctx, s.repo, s.images, s.syncer, "alice", "sw1", req)
}

func (s *SplitSuite) captureSplit() (copied *repository.Switch, changes *repository.SplitChanges) {
	copied, changes = &repository.Switch{}, &repository.SplitChanges{}
	s.repo.EXPECT().Split(mock.Anything, "sw1", mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, c repository.Switch, ch repository.SplitChanges) error {
			*copied, *changes = c, ch
			return nil
		})
	return copied, changes
}

func rest(quantity int, price float64) *repository.BulkPurchase {
	p := delivered(quantity, price)
	return &p
}

func (s *SplitSuite) TestPartOfAPurchase_ProratesQuantityAndPrice() {
	s.withSwitch(repository.Switch{
		Name:      "Yellow",
		Notes:     new("stock"),
		Purchases: repository.BulkPurchases{delivered(70, 45)},
	})
	copied, changes := s.captureSplit()

	got, fieldErrs, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().NoError(err)
	s.Empty(fieldErrs)
	s.Equal(copied, got)
	s.NotEmpty(copied.ID)
	s.NotEqual("sw1", copied.ID)
	s.Equal("Yellow", copied.Name)
	s.Equal(new("stock"), copied.Notes)
	s.Equal(lubed(), copied.Mods)

	s.Require().Len(copied.Purchases, 1)
	s.Equal(20, copied.Purchases[0].Quantity)
	s.Equal(new(12.86), copied.Purchases[0].Price)
	s.Equal(new("Amazon"), copied.Purchases[0].Vendor)
	s.Equal(new("2026-01-15"), copied.Purchases[0].OrderDate)

	s.Equal(repository.SplitChanges{Count: 1, Purchases: []repository.PurchaseSplit{
		{Index: 0, Quantity: 70, Rest: rest(50, 32.14)},
	}}, *changes)
}

func (s *SplitSuite) TestWholePurchase_RemovesItFromTheOriginal() {
	s.withSwitch(repository.Switch{Purchases: repository.BulkPurchases{delivered(70, 45), delivered(20, 10)}})
	copied, changes := s.captureSplit()

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 1, Count: 20}}, Mods: lubed()})

	s.Require().NoError(err)
	s.Equal(repository.SplitChanges{Count: 2, Purchases: []repository.PurchaseSplit{{Index: 1, Quantity: 20}}}, *changes)
	s.Equal(repository.BulkPurchases{delivered(20, 10)}, copied.Purchases)
}

func (s *SplitSuite) TestAcrossTwoPurchases_CopyKeepsThePurchaseOrder() {
	s.withSwitch(repository.Switch{Purchases: repository.BulkPurchases{delivered(70, 45), delivered(35, 21)}})
	copied, changes := s.captureSplit()

	_, _, err := s.split(switchsplit.Request{
		Entries: []switchsplit.Entry{{Purchase: 1, Count: 35}, {Purchase: 0, Count: 55}},
		Mods:    lubed(),
	})

	s.Require().NoError(err)
	s.Require().Len(copied.Purchases, 2)
	s.Equal(55, copied.Purchases[0].Quantity)
	s.Equal(new(35.36), copied.Purchases[0].Price)
	s.Equal(35, copied.Purchases[1].Quantity)
	s.Equal(new(21.0), copied.Purchases[1].Price)

	s.Equal(repository.SplitChanges{Count: 2, Purchases: []repository.PurchaseSplit{
		{Index: 0, Quantity: 70, Rest: rest(15, 9.64)},
		{Index: 1, Quantity: 35},
	}}, *changes)
}

func (s *SplitSuite) TestNoPrice_LeavesBothUnpriced() {
	p := delivered(70, 0)
	p.Price = nil
	s.withSwitch(repository.Switch{Purchases: repository.BulkPurchases{p}})
	copied, changes := s.captureSplit()

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().NoError(err)
	s.Nil(copied.Purchases[0].Price)
	s.Nil(changes.Purchases[0].Rest.Price)
}

func (s *SplitSuite) TestModsReplaceTheOriginals() {
	s.withSwitch(repository.Switch{
		Mods:      repository.SwitchMods{Film: repository.SwitchFilm{Brand: new("TX")}},
		Purchases: repository.BulkPurchases{delivered(70, 45)},
	})
	copied, _ := s.captureSplit()

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().NoError(err)
	s.Equal(lubed(), copied.Mods)
}

func (s *SplitSuite) TestBrokenRules_ReportsEachAndWritesNothing() {
	notDelivered := delivered(70, 45)
	notDelivered.OrderStatus = new("Shipped")
	s.withSwitch(repository.Switch{Purchases: repository.BulkPurchases{delivered(70, 45), notDelivered}})

	got, fieldErrs, err := s.split(switchsplit.Request{
		Entries: []switchsplit.Entry{
			{Purchase: 0, Count: 71},
			{Purchase: 0, Count: 1},
			{Purchase: 1, Count: 1},
			{Purchase: 2, Count: 1},
		},
	})

	s.Require().NoError(err)
	s.Nil(got)
	s.Equal([]switchsplit.FieldError{
		{Field: "mods", Reason: "must set at least one mod"},
		{Field: "purchases[0].count", Reason: "must be between 1 and purchase 0's quantity, 70"},
		{Field: "purchases[1].purchase", Reason: "purchase 0 is listed more than once"},
		{Field: "purchases[2].purchase", Reason: "purchase 1 isn't Delivered"},
		{Field: "purchases[3].purchase", Reason: "the switch has no purchase 2"},
	}, fieldErrs)
}

func (s *SplitSuite) TestNoPurchasesOrUnapprovedMod_Reported() {
	s.withSwitch(repository.Switch{Purchases: repository.BulkPurchases{delivered(70, 45)}})

	_, fieldErrs, err := s.split(switchsplit.Request{
		Mods: repository.SwitchMods{Stem: repository.SwitchStemMod{Lube: new("NotALube")}},
	})

	s.Require().NoError(err)
	s.Equal([]switchsplit.FieldError{
		{Field: "mods.stem.lube", Reason: `"NotALube" is not an approved switch_lube value`},
		{Field: "purchases", Reason: "must take from at least one purchase"},
	}, fieldErrs)
}

func (s *SplitSuite) TestApprovedImage_CopiedWithItsStatus() {
	for name, status := range map[string]repository.ImageStatus{
		"approved":          repository.ImageStatusApproved,
		"before moderation": "",
	} {
		s.Run(name, func() {
			s.SetupTest()
			path := repository.SwitchImageKey("switches/alice/sw1/image/up1")
			s.withSwitch(repository.Switch{ImagePath: &path, ImageStatus: status, Purchases: repository.BulkPurchases{delivered(70, 45)}})
			var to repository.SwitchImageKey
			s.images.EXPECT().Copy(mock.Anything, path, mock.Anything).
				RunAndReturn(func(_ context.Context, _, k repository.SwitchImageKey) error {
					to = k
					return nil
				})
			copied, _ := s.captureSplit()
			var synced imagepublish.Item
			s.syncer.EXPECT().Sync(mock.Anything, mock.Anything).
				RunAndReturn(func(_ context.Context, item imagepublish.Item) error {
					synced = item
					return nil
				})

			_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

			s.Require().NoError(err)
			s.Equal(imagepublish.Item{Entity: imagekey.Switch, OwnerID: "alice", ID: copied.ID}, synced)
			s.True(strings.HasPrefix(string(to), "switches/alice/"+copied.ID+"/image/"), to)
			s.Equal(&to, copied.ImagePath)
			s.Equal(status, copied.ImageStatus)
		})
	}
}

func (s *SplitSuite) TestPendingOrRejectedImage_NotCopied() {
	for _, status := range []repository.ImageStatus{repository.ImageStatusPending, repository.ImageStatusRejected} {
		s.Run(string(status), func() {
			s.SetupTest()
			path := repository.SwitchImageKey("switches/alice/sw1/image/up1")
			s.withSwitch(repository.Switch{
				ImagePath: &path, ImageStatus: status, ImageRejectionReason: new("label"),
				Purchases: repository.BulkPurchases{delivered(70, 45)},
			})
			copied, _ := s.captureSplit()

			_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

			s.Require().NoError(err)
			s.Nil(copied.ImagePath)
			s.Empty(copied.ImageStatus)
			s.Nil(copied.ImageRejectionReason)
		})
	}
}

func (s *SplitSuite) TestWriteFails_DeletesTheCopiedImage() {
	path := repository.SwitchImageKey("switches/alice/sw1/image/up1")
	s.withSwitch(repository.Switch{ImagePath: &path, ImageStatus: repository.ImageStatusApproved, Purchases: repository.BulkPurchases{delivered(70, 45)}})
	var to repository.SwitchImageKey
	s.images.EXPECT().Copy(mock.Anything, path, mock.Anything).
		RunAndReturn(func(_ context.Context, _, k repository.SwitchImageKey) error {
			to = k
			return nil
		})
	s.repo.EXPECT().Split(mock.Anything, "sw1", mock.Anything, mock.Anything).Return(repository.ErrMutationConflict)
	s.images.EXPECT().Delete(mock.Anything, mock.MatchedBy(func(k repository.SwitchImageKey) bool { return k == to })).Return(nil)

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().ErrorIs(err, repository.ErrMutationConflict)
}

func (s *SplitSuite) TestImageCopyFails_WritesNothing() {
	path := repository.SwitchImageKey("switches/alice/sw1/image/up1")
	s.withSwitch(repository.Switch{ImagePath: &path, Purchases: repository.BulkPurchases{delivered(70, 45)}})
	s.images.EXPECT().Copy(mock.Anything, mock.Anything, mock.Anything).Return(errors.New("s3 unavailable"))

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().Error(err)
}

func (s *SplitSuite) TestSwitchMissing_ReturnsNotFound() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "sw1").Return(nil, repository.ErrNotFound)

	_, _, err := s.split(switchsplit.Request{Entries: []switchsplit.Entry{{Purchase: 0, Count: 20}}, Mods: lubed()})

	s.Require().ErrorIs(err, repository.ErrNotFound)
}
