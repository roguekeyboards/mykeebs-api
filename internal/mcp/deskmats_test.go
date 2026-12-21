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

type deskmatToolSuite struct {
	suite.Suite

	repo       *mocks.MockDeskmatRepository
	images     *mocks.MockDeskmatImageStore
	keycapSets *mocks.MockKeycapSetRepository
	prefs      *mocks.MockPreferencesReader
}

func (s *deskmatToolSuite) SetupTest() {
	s.repo = mocks.NewMockDeskmatRepository(s.T())
	s.images = mocks.NewMockDeskmatImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.prefs = mocks.NewMockPreferencesReader(s.T())
}

func (s *deskmatToolSuite) noPrefs() {
	s.prefs.EXPECT().GetPreferences(mock.Anything, callerID).Return(repository.ProfilePreferences{}, nil)
}

type HandleListDeskmatsSuite struct {
	deskmatToolSuite
}

func TestHandleListDeskmatsSuite(t *testing.T) {
	suite.Run(t, new(HandleListDeskmatsSuite))
}

func (s *HandleListDeskmatsSuite) TestOwnCollection_ListsEveryTierAndMapsSummaries() {
	s.repo.EXPECT().
		List(mock.Anything, callerID, []repository.Visibility{
			repository.VisibilityPublic, repository.VisibilityAuthenticated, repository.VisibilityPrivate,
		}, defaultListLimit, "").
		Return([]repository.Deskmat{{ID: "dm1", Brand: "Omnitype", Name: "Deskpad", Visibility: repository.VisibilityPrivate}}, "next", nil)
	s.noPrefs()

	_, out, err := handleListDeskmats(s.repo, s.prefs)(callerContext(s.T()), nil, schema.ListDeskmatsInput{})

	s.Require().NoError(err)
	s.Equal([]schema.DeskmatSummary{{ID: "dm1", Brand: "Omnitype", Name: "Deskpad", Visibility: new("private")}}, out.Deskmats)
	s.Equal("next", out.NextCursor)
}

func (s *HandleListDeskmatsSuite) TestInvalidCursor_ReturnsError() {
	s.repo.EXPECT().List(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "bad").Return(nil, "", repository.ErrInvalidCursor)

	_, _, err := handleListDeskmats(s.repo, s.prefs)(callerContext(s.T()), nil, schema.ListDeskmatsInput{Cursor: "bad"})

	s.ErrorContains(err, "invalid cursor")
}

type HandleGetDeskmatSuite struct {
	deskmatToolSuite
}

func TestHandleGetDeskmatSuite(t *testing.T) {
	suite.Run(t, new(HandleGetDeskmatSuite))
}

func (s *HandleGetDeskmatSuite) get() (schema.GetDeskmatOutput, error) {
	_, out, err := handleGetDeskmat(s.repo, s.keycapSets, s.prefs)(callerContext(s.T()), nil, schema.GetDeskmatInput{DeskmatID: "dm1"})
	return out, err
}

func (s *HandleGetDeskmatSuite) TestKeycapSetExists_KeepsID() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(&repository.Deskmat{ID: "dm1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(&repository.KeycapSet{ID: "ks1"}, nil)
	s.noPrefs()

	out, err := s.get()

	s.Require().NoError(err)
	s.Equal(new("ks1"), out.Deskmat.KeycapSetID)
}

func (s *HandleGetDeskmatSuite) TestKeycapSetDeleted_OmitsID() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(&repository.Deskmat{ID: "dm1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, repository.ErrNotFound)
	s.noPrefs()

	out, err := s.get()

	s.Require().NoError(err)
	s.Nil(out.Deskmat.KeycapSetID)
}

func (s *HandleGetDeskmatSuite) TestKeycapSetReadFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(&repository.Deskmat{ID: "dm1", UserID: callerID, KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, errors.New("boom"))
	s.noPrefs()

	_, err := s.get()

	s.EqualError(err, "failed to get deskmat")
}

func (s *HandleGetDeskmatSuite) TestNotFound_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(nil, repository.ErrNotFound)

	_, err := s.get()

	s.ErrorIs(err, errDeskmatNotFound)
}

type HandleCreateDeskmatSuite struct {
	deskmatToolSuite
}

func TestHandleCreateDeskmatSuite(t *testing.T) {
	suite.Run(t, new(HandleCreateDeskmatSuite))
}

func (s *HandleCreateDeskmatSuite) create(in schema.DeskmatInput) (schema.CreateDeskmatOutput, error) {
	_, out, err := handleCreateDeskmat(s.repo, s.keycapSets, s.prefs)(callerContext(s.T()), nil, schema.CreateDeskmatInput{DeskmatInput: in})
	return out, err
}

func (s *HandleCreateDeskmatSuite) TestValidInput_Creates() {
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(&repository.KeycapSet{ID: "ks1"}, nil)
	s.noPrefs()
	s.repo.EXPECT().
		Create(mock.Anything, mock.MatchedBy(func(dm repository.Deskmat) bool {
			return dm.ID != "" && dm.Brand == "Omnitype" && *dm.Material == "Cork" && *dm.KeycapSetID == "ks1"
		})).
		RunAndReturn(func(_ context.Context, dm repository.Deskmat) (*repository.Deskmat, error) {
			dm.UserID = callerID
			return &dm, nil
		})

	out, err := s.create(schema.DeskmatInput{Brand: "Omnitype", Name: "Deskpad", Material: new("Cork"), KeycapSetID: new("ks1"), Visibility: "public"})

	s.Require().NoError(err)
	s.NotEmpty(out.Deskmat.ID)
	s.Equal(new("ks1"), out.Deskmat.KeycapSetID)
}

func (s *HandleCreateDeskmatSuite) TestUnknownKeycapSet_ReturnsError() {
	s.keycapSets.EXPECT().Get(mock.Anything, callerID, "ks1").Return(nil, repository.ErrNotFound)

	_, err := s.create(schema.DeskmatInput{Brand: "Omnitype", Name: "Deskpad", KeycapSetID: new("ks1"), Visibility: "public"})

	s.EqualError(err, `keycap_set_id: "ks1" does not reference a keycap set in your collection`)
}

func (s *HandleCreateDeskmatSuite) TestUnapprovedMaterial_ReturnsError() {
	_, err := s.create(schema.DeskmatInput{Brand: "Omnitype", Name: "Deskpad", Material: new("Plywood"), Visibility: "public"})

	s.ErrorContains(err, "material")
}

func (s *HandleCreateDeskmatSuite) TestDeliveryBeforeOrder_ReturnsError() {
	_, err := s.create(schema.DeskmatInput{
		Brand: "Omnitype", Name: "Deskpad", Visibility: "public",
		Purchase: &schema.DeskmatPurchaseInput{OrderDate: new("2026-03-01"), DeliveryDate: new("2026-02-01")},
	})

	s.ErrorContains(err, "purchase.delivery_date")
}

type HandleUpdateDeskmatSuite struct {
	deskmatToolSuite
}

func TestHandleUpdateDeskmatSuite(t *testing.T) {
	suite.Run(t, new(HandleUpdateDeskmatSuite))
}

func (s *HandleUpdateDeskmatSuite) TestNotFound_ReturnsError() {
	s.noPrefs()
	s.repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(dm repository.Deskmat) bool { return dm.ID == "dm1" })).Return(nil, repository.ErrNotFound)

	_, _, err := handleUpdateDeskmat(s.repo, s.keycapSets, ipmocks.NewMockSyncer(s.T()), s.prefs)(callerContext(s.T()), nil, schema.UpdateDeskmatInput{
		DeskmatID: "dm1", DeskmatInput: schema.DeskmatInput{Brand: "Omnitype", Name: "Deskpad", Visibility: "public"},
	})

	s.ErrorIs(err, errMutationNotFound)
}

type HandleDeleteDeskmatSuite struct {
	deskmatToolSuite
}

func TestHandleDeleteDeskmatSuite(t *testing.T) {
	suite.Run(t, new(HandleDeleteDeskmatSuite))
}

func (s *HandleDeleteDeskmatSuite) TestDeletesImagesThenDeskmat() {
	key := repository.DeskmatImageKey("deskmats/caller-0001/dm1/images/front")
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: map[string]repository.DeskmatImageEntry{"front": {Path: key}}}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().Delete(mock.Anything, "dm1").Return(nil).NotBefore(deleted)

	_, _, err := handleDeleteDeskmat(s.repo, s.images)(callerContext(s.T()), nil, schema.DeleteDeskmatInput{DeskmatID: "dm1"})

	s.Require().NoError(err)
}

func (s *HandleDeleteDeskmatSuite) TestFailure_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(nil, errors.New("boom"))

	_, _, err := handleDeleteDeskmat(s.repo, s.images)(callerContext(s.T()), nil, schema.DeleteDeskmatInput{DeskmatID: "dm1"})

	s.EqualError(err, "failed to delete deskmat")
}

type HandleDeskmatImagesSuite struct {
	deskmatToolSuite

	uploads *mocks.MockUploadCounter
}

func TestHandleDeskmatImagesSuite(t *testing.T) {
	suite.Run(t, new(HandleDeskmatImagesSuite))
}

func (s *HandleDeskmatImagesSuite) SetupTest() {
	s.deskmatToolSuite.SetupTest()
	s.uploads = mocks.NewMockUploadCounter(s.T())
}

func (s *HandleDeskmatImagesSuite) expectDeskmat(images int) {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: gallery[repository.DeskmatImageEntry](images)}, nil)
}

func (s *HandleDeskmatImagesSuite) TestAdd_PresignsThenRecords() {
	s.expectDeskmat(0)
	s.uploads.EXPECT().Increment(mock.Anything, mock.Anything, int64(500), mock.Anything).Return(nil)
	presigned := s.images.EXPECT().
		PresignPut(mock.Anything, mock.Anything, "image/webp", int64(1024)).
		Return("https://example.com/put", nil).Call
	s.repo.EXPECT().AddImage(mock.Anything, "dm1", mock.Anything).Return(nil).NotBefore(presigned)

	_, out, err := handleAddDeskmatImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(callerContext(s.T()), nil,
		schema.AddDeskmatImageInput{DeskmatID: "dm1", ContentType: "image/webp", SizeBytes: 1024})

	s.Require().NoError(err)
	s.NotEmpty(out.ImageID)
	s.Equal("https://example.com/put", out.UploadURL)
}

func (s *HandleDeskmatImagesSuite) TestAdd_AtLimit_ReturnsError() {
	s.expectDeskmat(0)
	s.uploads.EXPECT().Increment(mock.Anything, mock.Anything, int64(500), mock.Anything).Return(nil)
	s.images.EXPECT().PresignPut(mock.Anything, mock.Anything, "image/webp", int64(1024)).Return("https://example.com/put", nil)
	s.repo.EXPECT().AddImage(mock.Anything, "dm1", mock.Anything).Return(repository.ErrImageLimitReached)

	_, _, err := handleAddDeskmatImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(callerContext(s.T()), nil,
		schema.AddDeskmatImageInput{DeskmatID: "dm1", ContentType: "image/webp", SizeBytes: 1024})

	s.ErrorIs(err, errImageLimitReached)
}

func (s *HandleDeskmatImagesSuite) TestAdd_GalleryFull_ReturnsError() {
	s.expectDeskmat(repository.MaxImagesPerItem)

	_, _, err := handleAddDeskmatImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(callerContext(s.T()), nil,
		schema.AddDeskmatImageInput{DeskmatID: "dm1", ContentType: "image/webp", SizeBytes: 1024})

	s.ErrorIs(err, errImageLimitReached)
}

func (s *HandleDeskmatImagesSuite) TestAdd_NotFound_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").Return(nil, repository.ErrNotFound)

	_, _, err := handleAddDeskmatImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(callerContext(s.T()), nil,
		schema.AddDeskmatImageInput{DeskmatID: "dm1", ContentType: "image/webp", SizeBytes: 1024})

	s.ErrorIs(err, errMutationNotFound)
}

func (s *HandleDeskmatImagesSuite) TestDelete_DeletesObjectThenEntry() {
	key := repository.DeskmatImageKey("deskmats/caller-0001/dm1/images/front")
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: map[string]repository.DeskmatImageEntry{"front": {Path: key}}}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().DeleteImage(mock.Anything, "dm1", "front").Return(&key, nil).NotBefore(deleted)

	_, _, err := handleDeleteDeskmatImage(s.repo, s.images)(callerContext(s.T()), nil, schema.DeleteDeskmatImageInput{DeskmatID: "dm1", ImageID: "front"})

	s.Require().NoError(err)
}

func (s *HandleDeskmatImagesSuite) TestList_OwnerSeesStatus() {
	s.repo.EXPECT().Get(mock.Anything, callerID, "dm1").
		Return(&repository.Deskmat{ID: "dm1", UserID: callerID, Visibility: repository.VisibilityPrivate, Images: map[string]repository.DeskmatImageEntry{
			"front": {Path: "deskmats/caller-0001/dm1/images/front", Status: repository.ImageStatusPending},
		}}, nil)

	_, out, err := handleListDeskmatImages(s.repo, mocks.NewMockDeskmatImageStore(s.T()))(callerContext(s.T()), nil, schema.ListDeskmatImagesInput{DeskmatID: "dm1"})

	s.Require().NoError(err)
	s.Equal([]schema.DeskmatImage{{ImageID: "front", Status: new("pending")}}, out.Images)
}
