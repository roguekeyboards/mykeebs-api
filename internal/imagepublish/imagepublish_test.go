package imagepublish

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	repomocks "github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type PublisherSuite struct {
	suite.Suite
	keyboards  *repomocks.MockKeyboardRepository
	builds     *repomocks.MockBuildRepository
	switches   *repomocks.MockSwitchRepository
	ecParts    *repomocks.MockECPartRepository
	deskmats   *repomocks.MockDeskmatRepository
	artisans   *repomocks.MockArtisanRepository
	keycapSets *repomocks.MockKeycapSetRepository
	profiles   *repomocks.MockProfileRepository
	store      *repomocks.MockPublicImageStore
	publisher  *Publisher
}

func TestPublisherSuite(t *testing.T) {
	suite.Run(t, new(PublisherSuite))
}

func (s *PublisherSuite) SetupTest() {
	s.keyboards = repomocks.NewMockKeyboardRepository(s.T())
	s.builds = repomocks.NewMockBuildRepository(s.T())
	s.switches = repomocks.NewMockSwitchRepository(s.T())
	s.ecParts = repomocks.NewMockECPartRepository(s.T())
	s.deskmats = repomocks.NewMockDeskmatRepository(s.T())
	s.artisans = repomocks.NewMockArtisanRepository(s.T())
	s.keycapSets = repomocks.NewMockKeycapSetRepository(s.T())
	s.profiles = repomocks.NewMockProfileRepository(s.T())
	s.store = repomocks.NewMockPublicImageStore(s.T())
	s.publisher = &Publisher{
		Keyboards: s.keyboards, Builds: s.builds, Switches: s.switches, ECParts: s.ecParts,
		Deskmats: s.deskmats, Artisans: s.artisans, KeycapSets: s.keycapSets, Profiles: s.profiles,
		Store: s.store,
	}
}

func (s *PublisherSuite) expectPublished(keys ...string) {
	for _, key := range keys {
		s.store.EXPECT().Publish(mock.Anything, key).Return(nil).Once()
	}
}

func (s *PublisherSuite) expectUnpublished(keys ...string) {
	for _, key := range keys {
		s.store.EXPECT().Unpublish(mock.Anything, key).Return(nil).Once()
	}
}

func (s *PublisherSuite) sync(item Item) {
	s.Require().NoError(s.publisher.Sync(s.T().Context(), item))
}

func ptr[T any](v T) *T { return &v }

func (s *PublisherSuite) TestPublicKeyboard_PublishesApprovedImagesAndUnpublishesTheRest() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(&repository.Keyboard{
		Visibility: repository.VisibilityPublic,
		Images: map[string]repository.KeyboardImageEntry{
			"approved": {Path: "keyboards/alice/kb1/images/approved", Status: repository.ImageStatusApproved},
			"legacy":   {Path: "keyboards/alice/kb1/images/legacy"},
			"already":  {Path: "keyboards/alice/kb1/images/already", Status: repository.ImageStatusApproved},
			"pending":  {Path: "keyboards/alice/kb1/images/pending", Status: repository.ImageStatusPending},
			"rejected": {Path: "keyboards/alice/kb1/images/rejected", Status: repository.ImageStatusRejected},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "keyboards/alice/kb1/").Return([]string{
		"keyboards/alice/kb1/images/already",
		"keyboards/alice/kb1/images/rejected",
		"keyboards/alice/kb1/images/deleted",
	}, nil)
	s.expectPublished("keyboards/alice/kb1/images/approved", "keyboards/alice/kb1/images/legacy")
	s.expectUnpublished("keyboards/alice/kb1/images/rejected", "keyboards/alice/kb1/images/deleted")

	s.sync(Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})
}

func (s *PublisherSuite) TestAuthenticatedKeyboard_UnpublishesEveryCopy() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(&repository.Keyboard{
		Visibility: repository.VisibilityAuthenticated,
		Images: map[string]repository.KeyboardImageEntry{
			"i1": {Path: "keyboards/alice/kb1/images/i1", Status: repository.ImageStatusApproved},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "keyboards/alice/kb1/").Return([]string{"keyboards/alice/kb1/images/i1"}, nil)
	s.expectUnpublished("keyboards/alice/kb1/images/i1")

	s.sync(Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})
}

func (s *PublisherSuite) TestMissingItem_UnpublishesEveryCopy() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(nil, repository.ErrNotFound)
	s.store.EXPECT().List(mock.Anything, "keyboards/alice/kb1/").Return([]string{"keyboards/alice/kb1/images/i1"}, nil)
	s.expectUnpublished("keyboards/alice/kb1/images/i1")

	s.sync(Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})
}

func (s *PublisherSuite) TestPublicBuild_PublishesApprovedImages() {
	s.builds.EXPECT().Get(mock.Anything, "alice", "b1").Return(&repository.Build{
		Visibility: repository.VisibilityPublic,
		Images: map[string]repository.BuildImageEntry{
			"i1": {Path: "builds/alice/b1/images/i1", Status: repository.ImageStatusApproved},
			"i2": {Path: "builds/alice/b1/images/i2", Status: repository.ImageStatusPending},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "builds/alice/b1/").Return(nil, nil)
	s.expectPublished("builds/alice/b1/images/i1")

	s.sync(Item{Entity: imagekey.Build, OwnerID: "alice", ID: "b1"})
}

func (s *PublisherSuite) TestPublicDeskmat_PublishesApprovedImages() {
	s.deskmats.EXPECT().Get(mock.Anything, "alice", "dm1").Return(&repository.Deskmat{
		Visibility: repository.VisibilityPublic,
		Images: map[string]repository.DeskmatImageEntry{
			"i1": {Path: "deskmats/alice/dm1/images/i1", Status: repository.ImageStatusApproved},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "deskmats/alice/dm1/").Return(nil, nil)
	s.expectPublished("deskmats/alice/dm1/images/i1")

	s.sync(Item{Entity: imagekey.Deskmat, OwnerID: "alice", ID: "dm1"})
}

func (s *PublisherSuite) TestPublicSwitch_PublishesItsApprovedImage() {
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&repository.Switch{
		Visibility:  repository.VisibilityPublic,
		ImagePath:   ptr(repository.SwitchImageKey("switches/alice/sw1/image/up1")),
		ImageStatus: repository.ImageStatusApproved,
	}, nil)
	s.store.EXPECT().List(mock.Anything, "switches/alice/sw1/").Return(nil, nil)
	s.expectPublished("switches/alice/sw1/image/up1")

	s.sync(Item{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"})
}

func (s *PublisherSuite) TestPublicSwitchWithNoImage_UnpublishesEveryCopy() {
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&repository.Switch{Visibility: repository.VisibilityPublic}, nil)
	s.store.EXPECT().List(mock.Anything, "switches/alice/sw1/").Return([]string{"switches/alice/sw1/image/up0"}, nil)
	s.expectUnpublished("switches/alice/sw1/image/up0")

	s.sync(Item{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"})
}

func (s *PublisherSuite) TestPublicECPart_PublishesItsApprovedImage() {
	s.ecParts.EXPECT().Get(mock.Anything, "alice", "p1").Return(&repository.ECPart{
		Visibility:  repository.VisibilityPublic,
		ImagePath:   ptr(repository.ECPartImageKey("ec-parts/alice/p1/image/up1")),
		ImageStatus: repository.ImageStatusApproved,
	}, nil)
	s.store.EXPECT().List(mock.Anything, "ec-parts/alice/p1/").Return(nil, nil)
	s.expectPublished("ec-parts/alice/p1/image/up1")

	s.sync(Item{Entity: imagekey.ECPart, OwnerID: "alice", ID: "p1"})
}

func (s *PublisherSuite) TestPublicArtisanWithAPendingImage_PublishesNothing() {
	s.artisans.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{
		Visibility:  repository.VisibilityPublic,
		ImagePath:   ptr(repository.ArtisanImageKey("artisans/alice/a1/image/up1")),
		ImageStatus: repository.ImageStatusPending,
	}, nil)
	s.store.EXPECT().List(mock.Anything, "artisans/alice/a1/").Return(nil, nil)

	s.sync(Item{Entity: imagekey.Artisan, OwnerID: "alice", ID: "a1"})
}

func (s *PublisherSuite) TestPublicKeycapSet_PublishesEachKitsApprovedImage() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "set1").Return(&repository.KeycapSet{
		Visibility: repository.VisibilityPublic,
		Kits: map[string]repository.KeycapKit{
			"base":   {ImagePath: ptr(repository.KeycapKitImageKey("keycap-sets/alice/set1/kits/base/image/up1")), ImageStatus: repository.ImageStatusApproved},
			"novel":  {ImagePath: ptr(repository.KeycapKitImageKey("keycap-sets/alice/set1/kits/novel/image/up2")), ImageStatus: repository.ImageStatusRejected},
			"spacer": {},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "keycap-sets/alice/set1/").Return(nil, nil)
	s.expectPublished("keycap-sets/alice/set1/kits/base/image/up1")

	s.sync(Item{Entity: imagekey.KeycapKit, OwnerID: "alice", ID: "set1"})
}

func (s *PublisherSuite) TestDiscoverableProfile_PublishesItsApprovedAvatar() {
	s.profiles.EXPECT().Get(mock.Anything, "alice").Return(&repository.Profile{
		Discoverable: true,
		AvatarPath:   ptr(repository.ProfileImageKey("profiles/alice/avatar/up1")),
		AvatarStatus: repository.ImageStatusApproved,
	}, nil)
	s.store.EXPECT().List(mock.Anything, "profiles/alice/avatar/").Return(nil, nil)
	s.expectPublished("profiles/alice/avatar/up1")

	s.sync(Item{Entity: imagekey.Profile, OwnerID: "alice"})
}

func (s *PublisherSuite) TestHiddenProfile_UnpublishesItsAvatar() {
	s.profiles.EXPECT().Get(mock.Anything, "alice").Return(&repository.Profile{
		AvatarPath:   ptr(repository.ProfileImageKey("profiles/alice/avatar/up1")),
		AvatarStatus: repository.ImageStatusApproved,
	}, nil)
	s.store.EXPECT().List(mock.Anything, "profiles/alice/avatar/").Return([]string{"profiles/alice/avatar/up1"}, nil)
	s.expectUnpublished("profiles/alice/avatar/up1")

	s.sync(Item{Entity: imagekey.Profile, OwnerID: "alice"})
}

func (s *PublisherSuite) TestReadError_ChangesNothing() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(nil, errors.New("dynamodb: throttled"))

	err := s.publisher.Sync(s.T().Context(), Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})

	s.Require().ErrorContains(err, "dynamodb: throttled")
}

func (s *PublisherSuite) TestPublishError_Propagates() {
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&repository.Switch{
		Visibility: repository.VisibilityPublic,
		ImagePath:  ptr(repository.SwitchImageKey("switches/alice/sw1/image/up1")),
	}, nil)
	s.store.EXPECT().List(mock.Anything, "switches/alice/sw1/").Return(nil, nil)
	s.store.EXPECT().Publish(mock.Anything, mock.Anything).Return(errors.New("s3: access denied"))

	err := s.publisher.Sync(s.T().Context(), Item{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"})

	s.Require().ErrorContains(err, "s3: access denied")
}

func (s *PublisherSuite) TestMissingFile_SyncsTheRestAndReportsIt() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(&repository.Keyboard{
		Visibility: repository.VisibilityPublic,
		Images: map[string]repository.KeyboardImageEntry{
			"gone": {Path: "keyboards/alice/kb1/images/gone", Status: repository.ImageStatusApproved},
		},
	}, nil)
	s.store.EXPECT().List(mock.Anything, "keyboards/alice/kb1/").Return([]string{"keyboards/alice/kb1/images/stale"}, nil)
	s.store.EXPECT().Publish(mock.Anything, "keyboards/alice/kb1/images/gone").Return(repository.ErrNotFound)
	s.expectUnpublished("keyboards/alice/kb1/images/stale")

	err := s.publisher.Sync(s.T().Context(), Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})

	var missing *MissingFilesError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{"keyboards/alice/kb1/images/gone"}, missing.Keys)
}

func (s *PublisherSuite) TestUnknownEntity_Errors() {
	err := s.publisher.Sync(s.T().Context(), Item{Entity: "widget", OwnerID: "alice", ID: "w1"})

	s.Require().Error(err)
}

func (s *PublisherSuite) TestSyncAll_SyncsEachItemWithAnImageOnce() {
	s.store.EXPECT().EachImage(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, fn func(string) error) error {
		for _, key := range []string{
			"switches/alice/sw1/image/up1",
			"keycap-sets/alice/set1/kits/base/image/up1",
			"keycap-sets/alice/set1/kits/novel/image/up2",
			"stray-object",
		} {
			if err := fn(key); err != nil {
				return err
			}
		}
		return nil
	})
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "set1").Return(&repository.KeycapSet{Visibility: repository.VisibilityPrivate}, nil).Once()
	s.store.EXPECT().List(mock.Anything, "keycap-sets/alice/set1/").Return(nil, nil).Once()
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&repository.Switch{Visibility: repository.VisibilityPrivate}, nil).Once()
	s.store.EXPECT().List(mock.Anything, "switches/alice/sw1/").Return(nil, nil).Once()

	var synced []Item
	skipped, err := s.publisher.SyncAll(s.T().Context(), func(item Item) { synced = append(synced, item) })

	s.Require().NoError(err)
	s.Equal([]string{"stray-object"}, skipped)
	s.Equal([]Item{
		{Entity: imagekey.KeycapKit, OwnerID: "alice", ID: "set1"},
		{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"},
	}, synced)
}

func (s *PublisherSuite) TestSyncAll_CarriesOnPastMissingFilesAndReportsThemAll() {
	s.store.EXPECT().EachImage(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, fn func(string) error) error {
		_ = fn("artisans/alice/a1/image/up1")
		return fn("switches/alice/sw1/image/up1")
	})
	s.artisans.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{
		Visibility: repository.VisibilityPublic,
		ImagePath:  ptr(repository.ArtisanImageKey("artisans/alice/a1/image/up0")),
	}, nil)
	s.store.EXPECT().List(mock.Anything, "artisans/alice/a1/").Return(nil, nil)
	s.store.EXPECT().Publish(mock.Anything, "artisans/alice/a1/image/up0").Return(repository.ErrNotFound)
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(&repository.Switch{
		Visibility: repository.VisibilityPublic,
		ImagePath:  ptr(repository.SwitchImageKey("switches/alice/sw1/image/up0")),
	}, nil)
	s.store.EXPECT().List(mock.Anything, "switches/alice/sw1/").Return(nil, nil)
	s.store.EXPECT().Publish(mock.Anything, "switches/alice/sw1/image/up0").Return(repository.ErrNotFound)

	synced := 0
	_, err := s.publisher.SyncAll(s.T().Context(), func(Item) { synced++ })

	var missing *MissingFilesError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{"artisans/alice/a1/image/up0", "switches/alice/sw1/image/up0"}, missing.Keys)
	s.Equal(2, synced)
}

func (s *PublisherSuite) TestSyncAll_StopsAtTheFirstSyncError() {
	s.store.EXPECT().EachImage(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, fn func(string) error) error {
		_ = fn("artisans/alice/a1/image/up1")
		return fn("switches/alice/sw1/image/up1")
	})
	s.artisans.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, errors.New("dynamodb: throttled"))

	synced := 0
	_, err := s.publisher.SyncAll(s.T().Context(), func(Item) { synced++ })

	s.Require().ErrorContains(err, "dynamodb: throttled")
	s.Zero(synced)
}

func (s *PublisherSuite) TestSyncOrLog_SwallowsTheError() {
	s.keyboards.EXPECT().Get(mock.Anything, "alice", "kb1").Return(nil, errors.New("dynamodb: throttled"))

	s.NotPanics(func() {
		SyncOrLog(s.T().Context(), s.publisher, Item{Entity: imagekey.Keyboard, OwnerID: "alice", ID: "kb1"})
	})
}
