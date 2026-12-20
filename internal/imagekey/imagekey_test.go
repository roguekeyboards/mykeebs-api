package imagekey

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ParseSuite struct {
	suite.Suite
	ctx context.Context
}

func TestParseSuite(t *testing.T) {
	suite.Run(t, new(ParseSuite))
}

func (s *ParseSuite) SetupTest() {
	s.ctx = apictx.WithUserID(context.Background(), "owner-1")
}

func (s *ParseSuite) parse(key string, err error) Ref {
	s.Require().NoError(err)
	ref, err := Parse(key)
	s.Require().NoError(err)
	return ref
}

func (s *ParseSuite) TestKeyboard() {
	key, err := repository.NewKeyboardImageKey(s.ctx, "kb-1", "img-1")
	s.Equal(Ref{Entity: Keyboard, OwnerID: "owner-1", ItemID: "kb-1", ImageID: "img-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestBuild() {
	key, err := repository.NewBuildImageKey(s.ctx, "build-1", "img-1")
	s.Equal(Ref{Entity: Build, OwnerID: "owner-1", ItemID: "build-1", ImageID: "img-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestSwitch() {
	key, err := repository.NewSwitchImageKey(s.ctx, "sw-1", "up-1")
	s.Equal(Ref{Entity: Switch, OwnerID: "owner-1", ItemID: "sw-1", ImageID: "up-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestECPart() {
	key, err := repository.NewECPartImageKey(s.ctx, "part-1", "up-1")
	s.Equal(Ref{Entity: ECPart, OwnerID: "owner-1", ItemID: "part-1", ImageID: "up-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestDeskmat() {
	key, err := repository.NewDeskmatImageKey(s.ctx, "dm-1", "img-1")
	s.Equal(Ref{Entity: Deskmat, OwnerID: "owner-1", ItemID: "dm-1", ImageID: "img-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestArtisan() {
	key, err := repository.NewArtisanImageKey(s.ctx, "art-1", "up-1")
	s.Equal(Ref{Entity: Artisan, OwnerID: "owner-1", ItemID: "art-1", ImageID: "up-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestKeycapKit() {
	key, err := repository.NewKeycapKitImageKey(s.ctx, "set-1", "kit-1", "up-1")
	s.Equal(Ref{Entity: KeycapKit, OwnerID: "owner-1", ItemID: "set-1", KitID: "kit-1", ImageID: "up-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestProfile() {
	key, err := repository.NewProfileImageKey(s.ctx, "up-1")
	s.Equal(Ref{Entity: Profile, OwnerID: "owner-1", ImageID: "up-1"}, s.parse(string(key), err))
}

func (s *ParseSuite) TestUnknown() {
	for _, key := range []string{
		"",
		"keyboards",
		"widgets/owner-1/w-1/images/img-1",
		"keyboards/owner-1/kb-1/image/img-1",
		"keyboards/owner-1/kb-1/images/img-1/extra",
		"keyboards//kb-1/images/img-1",
		"keyboards/owner-1/kb-1/images/",
		"/keyboards/owner-1/kb-1/images/img-1",
		"switches/owner-1/sw-1/image",
		"ec-parts/owner-1/part-1/images/up-1",
		"artisans/owner-1/art-1/images/up-1",
		"keycap-sets/owner-1/set-1/kits/kit-1/image",
		"profiles/owner-1/avatar",
	} {
		_, err := Parse(key)
		s.ErrorIs(err, ErrUnknownKey, key)
	}
}

type ItemPrefixSuite struct {
	suite.Suite
	ctx context.Context
}

func TestItemPrefixSuite(t *testing.T) {
	suite.Run(t, new(ItemPrefixSuite))
}

func (s *ItemPrefixSuite) SetupTest() {
	s.ctx = apictx.WithUserID(context.Background(), "owner-1")
}

func (s *ItemPrefixSuite) prefix(e Entity, itemID string) string {
	p, err := ItemPrefix(e, "owner-1", itemID)
	s.Require().NoError(err)
	return p
}

func (s *ItemPrefixSuite) TestPrefixesEachEntitysKeys() {
	keyboard, _ := repository.NewKeyboardImageKey(s.ctx, "kb-1", "img-1")
	build, _ := repository.NewBuildImageKey(s.ctx, "b-1", "img-1")
	deskmat, _ := repository.NewDeskmatImageKey(s.ctx, "dm-1", "img-1")
	sw, _ := repository.NewSwitchImageKey(s.ctx, "sw-1", "up-1")
	part, _ := repository.NewECPartImageKey(s.ctx, "part-1", "up-1")
	artisan, _ := repository.NewArtisanImageKey(s.ctx, "art-1", "up-1")
	kit, _ := repository.NewKeycapKitImageKey(s.ctx, "set-1", "kit-1", "up-1")
	avatar, _ := repository.NewProfileImageKey(s.ctx, "up-1")

	s.True(strings.HasPrefix(string(keyboard), s.prefix(Keyboard, "kb-1")))
	s.True(strings.HasPrefix(string(build), s.prefix(Build, "b-1")))
	s.True(strings.HasPrefix(string(deskmat), s.prefix(Deskmat, "dm-1")))
	s.True(strings.HasPrefix(string(sw), s.prefix(Switch, "sw-1")))
	s.True(strings.HasPrefix(string(part), s.prefix(ECPart, "part-1")))
	s.True(strings.HasPrefix(string(artisan), s.prefix(Artisan, "art-1")))
	s.True(strings.HasPrefix(string(kit), s.prefix(KeycapKit, "set-1")))
	s.True(strings.HasPrefix(string(avatar), s.prefix(Profile, "")))
}

func (s *ItemPrefixSuite) TestDoesNotPrefixAnotherItemWhoseIDStartsTheSame() {
	key, _ := repository.NewKeyboardImageKey(s.ctx, "kb-10", "img-1")
	s.False(strings.HasPrefix(string(key), s.prefix(Keyboard, "kb-1")))
}

func (s *ItemPrefixSuite) TestRejectsAnUnknownEntity() {
	_, err := ItemPrefix("widget", "owner-1", "w-1")
	s.Error(err)
}
