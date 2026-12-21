package repomcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type ImageModerationSuite struct {
	suite.Suite
}

func TestImageModerationSuite(t *testing.T) {
	suite.Run(t, new(ImageModerationSuite))
}

func ptr[T any](v T) *T { return &v }

func (s *ImageModerationSuite) keyboard(statuses ...repository.ImageStatus) repository.Keyboard {
	images := map[string]repository.KeyboardImageEntry{}
	for i, st := range statuses {
		id := string(st)
		if id == "" {
			id = "legacy"
		}
		images[id] = repository.KeyboardImageEntry{Path: repository.KeyboardImageKey("k/" + id), Seq: i, Status: st}
	}
	return repository.Keyboard{UserID: "alice", ID: "kb1", Images: images}
}

func (s *ImageModerationSuite) TestKeyboardHasImages() {
	pendingOnly := s.keyboard(repository.ImageStatusPending)
	s.True(Keyboard{}.ToMCP(pendingOnly, true, repository.ProfilePreferences{}).HasImages)
	s.False(Keyboard{}.ToMCP(pendingOnly, false, repository.ProfilePreferences{}).HasImages)
	s.False(Keyboard{}.ToMCPSummary(pendingOnly, false, repository.ProfilePreferences{}).HasImages)

	legacy := s.keyboard("")
	s.True(Keyboard{}.ToMCPSummary(legacy, false, repository.ProfilePreferences{}).HasImages, "no status reads as approved")
}

func (s *ImageModerationSuite) TestKeyboardImages_Owner_EveryImageWithStatus() {
	kb := s.keyboard(repository.ImageStatusPending, repository.ImageStatusApproved, repository.ImageStatusRejected)
	e := kb.Images["rejected"]
	e.RejectionReason = ptr("Explicit")
	kb.Images["rejected"] = e

	images := mocks.NewMockKeyboardImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, repository.KeyboardImageKey("k/approved"), false).Return("https://img/k/approved", nil)

	out, err := Keyboard{Images: images}.ImagesToMCP(s.T().Context(), kb, true)

	s.Require().NoError(err)
	s.Equal([]schema.KeyboardImage{
		{ImageID: "pending", Status: ptr("pending")},
		{ImageID: "approved", URL: ptr("https://img/k/approved"), Status: ptr("approved")},
		{ImageID: "rejected", Status: ptr("rejected"), RejectionReason: ptr("Explicit")},
	}, out)
}

func (s *ImageModerationSuite) TestKeyboardImages_NonOwner_ApprovedOnly() {
	kb := s.keyboard(repository.ImageStatusPending, repository.ImageStatusApproved, repository.ImageStatusRejected)

	images := mocks.NewMockKeyboardImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, repository.KeyboardImageKey("k/approved"), false).Return("https://img/k/approved", nil)

	out, err := Keyboard{Images: images}.ImagesToMCP(s.T().Context(), kb, false)

	s.Require().NoError(err)
	s.Equal([]schema.KeyboardImage{{ImageID: "approved", URL: ptr("https://img/k/approved")}}, out)
}

func (s *ImageModerationSuite) TestKeyboardImages_PublicKeyboard_PublicURLs() {
	kb := s.keyboard(repository.ImageStatusApproved)
	kb.Visibility = repository.VisibilityPublic

	images := mocks.NewMockKeyboardImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, repository.KeyboardImageKey("k/approved"), true).Return("https://img/public/k/approved", nil)

	out, err := Keyboard{Images: images}.ImagesToMCP(s.T().Context(), kb, false)

	s.Require().NoError(err)
	s.Equal([]schema.KeyboardImage{{ImageID: "approved", URL: ptr("https://img/public/k/approved")}}, out)
}

func (s *ImageModerationSuite) TestKeyboardImages_NonOwner_NoneApproved_EmptyNotNil() {
	out, err := Keyboard{Images: mocks.NewMockKeyboardImageStore(s.T())}.ImagesToMCP(s.T().Context(), s.keyboard(repository.ImageStatusPending), false)

	s.Require().NoError(err)
	s.Equal([]schema.KeyboardImage{}, out)
}

func (s *ImageModerationSuite) build(statuses ...repository.ImageStatus) repository.Build {
	images := map[string]repository.BuildImageEntry{}
	for i, st := range statuses {
		images[string(st)] = repository.BuildImageEntry{Path: repository.BuildImageKey("b/" + string(st)), Seq: i, Status: st}
	}
	return repository.Build{UserID: "alice", ID: "b1", Images: images}
}

func (s *ImageModerationSuite) TestBuildHasImages() {
	rejectedOnly := s.build(repository.ImageStatusRejected)
	s.True(Build{}.toMCP(rejectedOnly, true, repository.ProfilePreferences{}).HasImages)
	s.False(Build{}.toMCP(rejectedOnly, false, repository.ProfilePreferences{}).HasImages)
}

func (s *ImageModerationSuite) TestBuildImages() {
	b := s.build(repository.ImageStatusPending, repository.ImageStatusApproved)

	images := mocks.NewMockBuildImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, repository.BuildImageKey("b/approved"), false).Return("https://img/b/approved", nil)

	owner, err := Build{Images: images}.ImagesToMCP(s.T().Context(), b, true)
	s.Require().NoError(err)
	s.Equal([]schema.BuildImage{
		{ImageID: "pending", Status: ptr("pending")},
		{ImageID: "approved", URL: ptr("https://img/b/approved"), Status: ptr("approved")},
	}, owner)

	other, err := Build{Images: images}.ImagesToMCP(s.T().Context(), b, false)
	s.Require().NoError(err)
	s.Equal([]schema.BuildImage{{ImageID: "approved", URL: ptr("https://img/b/approved")}}, other)
}

func (s *ImageModerationSuite) TestSwitch() {
	path := repository.SwitchImageKey("s/1")
	sw := repository.Switch{ImagePath: &path, ImageStatus: repository.ImageStatusRejected, ImageRejectionReason: ptr("Violence")}

	owner, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), sw, true, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)
	s.True(owner.HasImage)
	s.Equal(ptr("rejected"), owner.ImageStatus)
	s.Equal(ptr("Violence"), owner.ImageRejectionReason)

	other, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), sw, false, repository.ProfilePreferences{}, availability.Usage{})
	s.Require().NoError(err)
	s.False(other.HasImage)
	s.Nil(other.ImageStatus)
	s.Nil(other.ImageRejectionReason)
	s.False(Switch{}.ToMCPSummary(sw, false, repository.ProfilePreferences{}, availability.Usage{}).HasImage)
}

func (s *ImageModerationSuite) TestSwitch_NoImage_NoStatus() {
	out, err := Switch{Images: mocks.NewMockSwitchImageStore(s.T())}.ToMCP(s.T().Context(), repository.Switch{}, true, repository.ProfilePreferences{}, availability.Usage{})

	s.Require().NoError(err)
	s.Nil(out.ImageStatus)
}

func (s *ImageModerationSuite) TestKeycapKit() {
	path := repository.KeycapKitImageKey("k/1")
	kit := repository.KeycapKit{KitID: "kit1", ImagePath: &path, ImageStatus: repository.ImageStatusPending}
	set := repository.KeycapSet{Kits: map[string]repository.KeycapKit{"kit1": kit}, PrimaryKitID: ptr("kit1")}

	owner, err := KeycapSet{Images: mocks.NewMockKeycapKitImageStore(s.T())}.KitToMCP(s.T().Context(), kit, true, repository.ProfilePreferences{}, false)
	s.Require().NoError(err)
	s.True(owner.HasImage)
	s.Equal(ptr("pending"), owner.ImageStatus)
	s.True(KeycapSet{}.ToMCPSummary(set, true, repository.ProfilePreferences{}, availability.Usage{}).PrimaryKitHasImage)

	other, err := KeycapSet{Images: mocks.NewMockKeycapKitImageStore(s.T())}.KitToMCP(s.T().Context(), kit, false, repository.ProfilePreferences{}, false)
	s.Require().NoError(err)
	s.False(other.HasImage)
	s.Nil(other.ImageStatus)
	s.False(KeycapSet{}.ToMCPSummary(set, false, repository.ProfilePreferences{}, availability.Usage{}).PrimaryKitHasImage)
}

func (s *ImageModerationSuite) TestProfile() {
	path := repository.ProfileImageKey("p/1")
	prof := repository.Profile{AvatarPath: &path, AvatarStatus: repository.ImageStatusApproved}

	images := mocks.NewMockProfileImageStore(s.T())
	images.EXPECT().GetURL(mock.Anything, path, false).Return("https://img/p/1", nil)

	owner, err := Profile{Images: images}.ToMCP(s.T().Context(), prof, true)
	s.Require().NoError(err)
	s.True(owner.HasAvatar)
	s.Equal(ptr("https://img/p/1"), owner.AvatarURL)
	s.Equal(ptr("approved"), owner.AvatarStatus)

	other, err := Profile{Images: images}.ToMCP(s.T().Context(), prof, false)
	s.Require().NoError(err)
	s.True(other.HasAvatar)
	s.Equal(ptr("https://img/p/1"), other.AvatarURL)
	s.Nil(other.AvatarStatus)

	prof.AvatarStatus = repository.ImageStatusPending
	s.False(Profile{}.ToMCPSummary(prof, false).HasAvatar)
	s.True(Profile{}.ToMCPSummary(prof, true).HasAvatar)
}
