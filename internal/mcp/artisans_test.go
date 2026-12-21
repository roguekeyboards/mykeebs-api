package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

type artisanToolSuite struct {
	suite.Suite

	repo       *mocks.MockArtisanRepository
	images     *mocks.MockArtisanImageStore
	keycapSets *mocks.MockKeycapSetRepository
	builds     *mocks.MockBuildRepository
	prefs      *mocks.MockPreferencesReader
	usedBy     []repository.Build
}

func (s *artisanToolSuite) SetupTest() {
	s.repo = mocks.NewMockArtisanRepository(s.T())
	s.images = mocks.NewMockArtisanImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.builds = mocks.NewMockBuildRepository(s.T())
	s.prefs = mocks.NewMockPreferencesReader(s.T())
	s.usedBy = nil
	s.builds.EXPECT().List(mock.Anything, callerID, mock.Anything, "", mock.Anything, "").
		RunAndReturn(func(context.Context, string, []repository.Visibility, string, int, string) ([]repository.Build, string, error) {
			return s.usedBy, "", nil
		}).Maybe()
}

func (s *artisanToolSuite) noPrefs() {
	s.prefs.EXPECT().GetPreferences(mock.Anything, callerID).Return(repository.ProfilePreferences{}, nil)
}

type HandleListArtisansSuite struct {
	artisanToolSuite
}

func TestHandleListArtisansSuite(t *testing.T) {
	suite.Run(t, new(HandleListArtisansSuite))
}

func (s *HandleListArtisansSuite) TestOwnCollection_ListsEveryTierAndMapsSummaries() {
	s.repo.EXPECT().
		List(mock.Anything, callerID, []repository.Visibility{
			repository.VisibilityPublic, repository.VisibilityAuthenticated, repository.VisibilityPrivate,
		}, "", defaultListLimit, "").
		Return([]repository.Artisan{{ID: "a1", Maker: "Rama Works", Name: "Enter", Visibility: repository.VisibilityPrivate}}, "next", nil)
	s.noPrefs()

	_, out, err := handleListArtisans(s.repo, s.builds, s.prefs)(callerContext(s.T()), nil, schema.ListArtisansInput{})

	s.Require().NoError(err)
	s.Equal([]schema.ArtisanSummary{{ID: "a1", Maker: "Rama Works", Name: "Enter", Visibility: new("private")}}, out.Artisans)
	s.Equal("next", out.NextCursor)
}

func (s *HandleListArtisansSuite) TestAvailableOnly_SkipsArtisansOnCurrentBuild() {
	delivered := repository.ArtisanPurchase{OrderStatus: new("Delivered")}
	s.repo.EXPECT().List(mock.Anything, callerID, mock.Anything, "", defaultListLimit, "").
		Return([]repository.Artisan{{ID: "a1", Purchase: delivered}, {ID: "a2", Purchase: delivered}}, "", nil)
	s.noPrefs()
	s.usedBy = []repository.Build{{Keyboard: "kb1", Artisans: []string{"a1"}}}

	_, out, err := handleListArtisans(s.repo, s.builds, s.prefs)(callerContext(s.T()), nil, schema.ListArtisansInput{AvailableOnly: true})

	s.Require().NoError(err)
	s.Require().Len(out.Artisans, 1)
	s.Equal("a2", out.Artisans[0].ID)
	s.True(out.Artisans[0].Available)
}

func (s *HandleListArtisansSuite) TestKeycapSetFilter_PassedToRepository() {
	s.repo.EXPECT().List(mock.Anything, callerID, mock.Anything, "ks1", defaultListLimit, "").Return([]repository.Artisan{}, "", nil)
	s.noPrefs()

	_, _, err := handleListArtisans(s.repo, s.builds, s.prefs)(callerContext(s.T()), nil, schema.ListArtisansInput{KeycapSetID: "ks1"})

	s.Require().NoError(err)
}

func (s *HandleListArtisansSuite) TestInvalidCursor_ReturnsError() {
	s.repo.EXPECT().List(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, "bad").Return(nil, "", repository.ErrInvalidCursor)

	_, _, err := handleListArtisans(s.repo, s.builds, s.prefs)(callerContext(s.T()), nil, schema.ListArtisansInput{Cursor: "bad"})

	s.ErrorContains(err, "invalid cursor")
}

type HandleGetArtisanSuite struct {
	artisanToolSuite
}

func TestHandleGetArtisanSuite(t *testing.T) {
	suite.Run(t, new(HandleGetArtisanSuite))
}

func (s *HandleGetArtisanSuite) get() (schema.GetArtisanOutput, error) {
	_, out, err := handleGetArtisan(s.repo, s.images, s.keycapSets, s.builds, s.prefs)(callerContext(s.T()), nil, schema.GetArtisanInput{ArtisanID: "a1"})
	return out, err
}

func (s *HandleGetArtisanSuite) TestKeycapSetExists_KeepsID() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(&repository.KeycapSet{ID: "ks1"}, nil)
	s.noPrefs()

	out, err := s.get()

	s.Require().NoError(err)
	s.Equal(new("ks1"), out.Artisan.KeycapSetID)
}

func (s *HandleGetArtisanSuite) TestKeycapSetDeleted_OmitsID() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, repository.ErrNotFound)
	s.noPrefs()

	out, err := s.get()

	s.Require().NoError(err)
	s.Nil(out.Artisan.KeycapSetID)
}

func (s *HandleGetArtisanSuite) TestKeycapSetReadFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, errors.New("boom"))
	s.noPrefs()

	_, err := s.get()

	s.EqualError(err, "failed to get artisan")
}

func (s *HandleGetArtisanSuite) TestNotFound_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(nil, repository.ErrNotFound)

	_, err := s.get()

	s.ErrorIs(err, errArtisanNotFound)
}

type HandleCreateArtisanSuite struct {
	artisanToolSuite
}

func TestHandleCreateArtisanSuite(t *testing.T) {
	suite.Run(t, new(HandleCreateArtisanSuite))
}

func (s *HandleCreateArtisanSuite) create(in schema.ArtisanInput) (schema.CreateArtisanOutput, error) {
	_, out, err := handleCreateArtisan(s.repo, s.images, s.keycapSets, s.prefs)(callerContext(s.T()), nil, schema.CreateArtisanInput{ArtisanInput: in})
	return out, err
}

func (s *HandleCreateArtisanSuite) TestValidInput_Creates() {
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(&repository.KeycapSet{ID: "ks1"}, nil)
	s.noPrefs()
	s.repo.EXPECT().
		Create(mock.Anything, mock.MatchedBy(func(a repository.Artisan) bool {
			return a.ID != "" && a.Maker == "Rama Works" && *a.Material == "Brass" && *a.KeycapSetID == "ks1"
		})).
		RunAndReturn(func(_ context.Context, a repository.Artisan) (*repository.Artisan, error) {
			a.UserID = callerID
			return &a, nil
		})

	out, err := s.create(schema.ArtisanInput{Maker: "Rama Works", Name: "Enter", Material: new("Brass"), KeycapSetID: new("ks1"), Visibility: "public"})

	s.Require().NoError(err)
	s.NotEmpty(out.Artisan.ID)
	s.Equal(new("ks1"), out.Artisan.KeycapSetID)
}

func (s *HandleCreateArtisanSuite) TestUnknownKeycapSet_ReturnsError() {
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, repository.ErrNotFound)

	_, err := s.create(schema.ArtisanInput{Maker: "Rama Works", Name: "Enter", KeycapSetID: new("ks1"), Visibility: "public"})

	s.EqualError(err, `keycap_set_id: "ks1" does not reference a keycap set in your collection`)
}

func (s *HandleCreateArtisanSuite) TestUnapprovedMaterial_ReturnsError() {
	_, err := s.create(schema.ArtisanInput{Maker: "Rama Works", Name: "Enter", Material: new("Cheese"), Visibility: "public"})

	s.ErrorContains(err, "material")
}

func (s *HandleCreateArtisanSuite) TestDeliveryBeforeOrder_ReturnsError() {
	_, err := s.create(schema.ArtisanInput{
		Maker: "Rama Works", Name: "Enter", Visibility: "public",
		Purchase: &schema.ArtisanPurchaseInput{OrderDate: new("2026-03-01"), DeliveryDate: new("2026-02-01")},
	})

	s.ErrorContains(err, "purchase.delivery_date")
}

type HandleUpdateArtisanSuite struct {
	artisanToolSuite
}

func TestHandleUpdateArtisanSuite(t *testing.T) {
	suite.Run(t, new(HandleUpdateArtisanSuite))
}

func (s *HandleUpdateArtisanSuite) TestNotFound_ReturnsError() {
	s.noPrefs()
	s.repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(a repository.Artisan) bool { return a.ID == "a1" })).Return(nil, repository.ErrNotFound)

	_, _, err := handleUpdateArtisan(s.repo, s.images, s.keycapSets, s.builds, ipmocks.NewMockSyncer(s.T()), s.prefs)(callerContext(s.T()), nil, schema.UpdateArtisanInput{
		ArtisanID: "a1", ArtisanInput: schema.ArtisanInput{Maker: "Rama Works", Name: "Enter", Visibility: "public"},
	})

	s.ErrorIs(err, errMutationNotFound)
}

type HandleDeleteArtisanSuite struct {
	artisanToolSuite
}

func TestHandleDeleteArtisanSuite(t *testing.T) {
	suite.Run(t, new(HandleDeleteArtisanSuite))
}

func (s *HandleDeleteArtisanSuite) TestDeletesImageThenArtisan() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, callerID, "a1").Return(nil, nil)
	key := repository.ArtisanImageKey("artisans/caller-0001/a1/image/up1")
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil).NotBefore(deleted)

	_, _, err := handleDeleteArtisan(s.repo, s.builds, mocks.NewMockBuildImageStore(s.T()), s.images)(callerContext(s.T()), nil, schema.DeleteArtisanInput{ArtisanID: "a1"})

	s.Require().NoError(err)
}

func (s *HandleDeleteArtisanSuite) TestFailure_ReturnsError() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, callerID, "a1").Return(nil, nil)
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(nil, errors.New("boom"))

	_, _, err := handleDeleteArtisan(s.repo, s.builds, mocks.NewMockBuildImageStore(s.T()), s.images)(callerContext(s.T()), nil, schema.DeleteArtisanInput{ArtisanID: "a1"})

	s.EqualError(err, "failed to delete artisan")
}

func (s *HandleDeleteArtisanSuite) TestUsedByBuild_BlocksWithBuildIDs() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, callerID, "a1").Return([]string{"b1"}, nil)

	_, _, err := handleDeleteArtisan(s.repo, s.builds, mocks.NewMockBuildImageStore(s.T()), s.images)(
		callerContext(s.T()), nil, schema.DeleteArtisanInput{ArtisanID: "a1"})

	s.EqualError(err, "artisan is still used by builds: b1")
}

func (s *HandleDeleteArtisanSuite) TestCascade_ReturnsDeletedBuildIDs() {
	s.builds.EXPECT().FindBuildsReferencingArtisan(mock.Anything, callerID, "a1").Return([]string{"b1"}, nil)
	s.builds.EXPECT().Get(mock.Anything, callerID, "b1").Return(&repository.Build{ID: "b1"}, nil)
	s.builds.EXPECT().Delete(mock.Anything, "b1").Return(nil)
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil)

	_, out, err := handleDeleteArtisan(s.repo, s.builds, mocks.NewMockBuildImageStore(s.T()), s.images)(
		callerContext(s.T()), nil, schema.DeleteArtisanInput{ArtisanID: "a1", OnDelete: "cascade"})

	s.Require().NoError(err)
	s.Equal([]string{"b1"}, out.DeletedBuildIDs)
}

type HandleArtisanImageSuite struct {
	artisanToolSuite

	uploads *mocks.MockUploadCounter
}

func TestHandleArtisanImageSuite(t *testing.T) {
	suite.Run(t, new(HandleArtisanImageSuite))
}

func (s *HandleArtisanImageSuite) SetupTest() {
	s.artisanToolSuite.SetupTest()
	s.uploads = mocks.NewMockUploadCounter(s.T())
}

func (s *HandleArtisanImageSuite) set(in schema.SetArtisanImageInput) (schema.SetArtisanImageOutput, error) {
	_, out, err := handleSetArtisanImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(callerContext(s.T()), nil, in)
	return out, err
}

func (s *HandleArtisanImageSuite) TestSet_ReplacingImage_PresignsThenDeletesPreviousThenSetsPath() {
	previous := repository.ArtisanImageKey("artisans/" + callerID + "/a1/image/old")
	reserved := expectUploadReserved(s.uploads)
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &previous}, nil)
	presigned := s.images.EXPECT().PresignPut(mock.Anything, mock.Anything, "image/webp", int64(1000)).Return("https://example.com/put", nil).NotBefore(reserved)
	deleted := s.images.EXPECT().Delete(mock.Anything, previous).Return(nil).NotBefore(presigned)
	s.repo.EXPECT().SetImagePath(mock.Anything, "a1", mock.MatchedBy(func(k repository.ArtisanImageKey) bool { return k != previous })).Return(nil).NotBefore(deleted)

	out, err := s.set(schema.SetArtisanImageInput{ArtisanID: "a1", ContentType: "image/webp", SizeBytes: 1000})

	s.Require().NoError(err)
	s.Equal("https://example.com/put", out.UploadURL)
}

func (s *HandleArtisanImageSuite) TestSet_UnapprovedType_ReturnsError() {
	_, err := s.set(schema.SetArtisanImageInput{ArtisanID: "a1", ContentType: "image/png", SizeBytes: 1000})

	s.Error(err)
}

func (s *HandleArtisanImageSuite) TestSet_ArtisanNotFound_ReturnsMutationNotFound() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(nil, repository.ErrNotFound)

	_, err := s.set(schema.SetArtisanImageInput{ArtisanID: "a1", ContentType: "image/webp", SizeBytes: 1000})

	s.ErrorIs(err, errMutationNotFound)
}

func (s *HandleArtisanImageSuite) TestDelete_DeletesObjectThenClearsPath() {
	key := repository.ArtisanImageKey("artisans/" + callerID + "/a1/image/u1")
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().ClearImagePath(mock.Anything, "a1").Return(&key, nil).NotBefore(deleted)

	_, _, err := handleDeleteArtisanImage(s.repo, s.images)(callerContext(s.T()), nil, schema.DeleteArtisanImageInput{ArtisanID: "a1"})

	s.Require().NoError(err)
}

func (s *HandleArtisanImageSuite) TestDelete_NoImage_SucceedsWithoutDeleting() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "a1").Return(&repository.Artisan{ID: "a1"}, nil)

	_, _, err := handleDeleteArtisanImage(s.repo, s.images)(callerContext(s.T()), nil, schema.DeleteArtisanImageInput{ArtisanID: "a1"})

	s.Require().NoError(err)
}
