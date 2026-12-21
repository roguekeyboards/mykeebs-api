package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/ownerprefs"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

type deskmatHandlerSuite struct {
	suite.Suite

	repo       *mocks.MockDeskmatRepository
	images     *mocks.MockDeskmatImageStore
	keycapSets *mocks.MockKeycapSetRepository
	prefs      repository.ProfilePreferences
}

func (s *deskmatHandlerSuite) SetupTest() {
	s.repo = mocks.NewMockDeskmatRepository(s.T())
	s.images = mocks.NewMockDeskmatImageStore(s.T())
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
	s.prefs = repository.ProfilePreferences{Currency: "USD"}
}

func (s *deskmatHandlerSuite) mapper() repoapi.Deskmat {
	return repoapi.Deskmat{Images: s.images, KeycapSetRepo: s.keycapSets}
}

func (s *deskmatHandlerSuite) request(ctx context.Context, method, body string, pathValues ...string) *http.Request {
	ctx = ownerprefs.WithPreferences(ctx, s.prefs)
	req := httptest.NewRequestWithContext(ctx, method, "/v1/users/alice/deskmats", strings.NewReader(body))
	req.SetPathValue("userId", "alice")
	for i := 0; i+1 < len(pathValues); i += 2 {
		req.SetPathValue(pathValues[i], pathValues[i+1])
	}
	return req
}

func (s *deskmatHandlerSuite) ownerCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "alice")
}

func (s *deskmatHandlerSuite) otherCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "bob")
}

func (s *deskmatHandlerSuite) invalidParams(rec *httptest.ResponseRecorder) []problem.InvalidParam {
	var body struct {
		InvalidParams []problem.InvalidParam `json:"invalid_params"`
	}
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &body))
	return body.InvalidParams
}

type ListDeskmatsSuite struct {
	deskmatHandlerSuite
}

func TestListDeskmatsSuite(t *testing.T) {
	suite.Run(t, new(ListDeskmatsSuite))
}

func (s *ListDeskmatsSuite) serve(ctx context.Context, query string) *httptest.ResponseRecorder {
	req := s.request(ctx, http.MethodGet, "")
	req.URL.RawQuery = query
	rec := httptest.NewRecorder()
	ListDeskmats(s.repo, s.mapper())(rec, req)
	return rec
}

func (s *ListDeskmatsSuite) TestOwner_ListsEveryVisibilityWithPrices() {
	s.prefs.ShowPriceToMe = true
	s.repo.EXPECT().
		List(mock.Anything, "alice", mock.MatchedBy(func(vis []repository.Visibility) bool { return len(vis) == 3 }), 20, "c1").
		Return([]repository.Deskmat{{UserID: "alice", ID: "dm1", Brand: "Omnitype", Purchase: repository.DeskmatPurchase{Price: new(35.0)}}}, "next", nil)

	rec := s.serve(s.ownerCtx(), "limit=20&cursor=c1")

	s.Equal(http.StatusOK, rec.Code)
	var page api.DeskmatListPage
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &page))
	s.Require().Len(*page.Items, 1)
	s.Equal(new(35.0), (*page.Items)[0].Purchase.Price)
	s.Equal(new("next"), page.NextCursor)
}

func (s *ListDeskmatsSuite) TestNonOwnerWithoutShowPriceToOthers_OmitsPrices() {
	s.repo.EXPECT().
		List(mock.Anything, "alice", mock.Anything, 0, "").
		Return([]repository.Deskmat{{UserID: "alice", ID: "dm1", Purchase: repository.DeskmatPurchase{Price: new(35.0)}}}, "", nil)

	rec := s.serve(s.otherCtx(), "")

	s.Equal(http.StatusOK, rec.Code)
	var page api.DeskmatListPage
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &page))
	s.Nil((*page.Items)[0].Purchase)
}

func (s *ListDeskmatsSuite) TestInvalidCursor_Returns400() {
	s.repo.EXPECT().List(mock.Anything, "alice", mock.Anything, 0, "bad").Return(nil, "", repository.ErrInvalidCursor)

	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), "cursor=bad").Code)
}

func (s *ListDeskmatsSuite) TestRepositoryError_Returns500() {
	s.repo.EXPECT().List(mock.Anything, "alice", mock.Anything, 0, "").Return(nil, "", errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx(), "").Code)
}

type GetDeskmatSuite struct {
	deskmatHandlerSuite
}

func TestGetDeskmatSuite(t *testing.T) {
	suite.Run(t, new(GetDeskmatSuite))
}

func (s *GetDeskmatSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	GetDeskmat(s.repo, s.mapper())(rec, s.request(ctx, http.MethodGet, "", "deskmatId", "dm1"))
	return rec
}

func (s *GetDeskmatSuite) TestPublicDeskmat_AnonymousSeesItWithKeycapSet() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{UserID: "alice", ID: "dm1", KeycapSetID: new("ks1"), Visibility: repository.VisibilityPublic}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Olivia"}, nil)

	rec := s.serve(s.T().Context())

	s.Equal(http.StatusOK, rec.Code)
	var got api.Deskmat
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Olivia"}, got.KeycapSet)
	s.Nil(got.Visibility)
}

func (s *GetDeskmatSuite) TestPrivateDeskmat_OtherUserGets404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{UserID: "alice", ID: "dm1", Visibility: repository.VisibilityPrivate}, nil)

	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}

func (s *GetDeskmatSuite) TestNotFound_Returns404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx()).Code)
}

func (s *GetDeskmatSuite) TestKeycapSetReadError_Returns500() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{UserID: "alice", ID: "dm1", KeycapSetID: new("ks1"), Visibility: repository.VisibilityPrivate}, nil)
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

type CreateDeskmatSuite struct {
	deskmatHandlerSuite
}

func TestCreateDeskmatSuite(t *testing.T) {
	suite.Run(t, new(CreateDeskmatSuite))
}

func (s *CreateDeskmatSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	CreateDeskmat(s.repo, s.keycapSets, s.mapper())(rec, s.request(ctx, http.MethodPost, body))
	return rec
}

func (s *CreateDeskmatSuite) TestSucceeds_WithKeycapSet() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").
		Return(&repository.KeycapSet{ID: "ks1", Brand: "GMK", Name: "Olivia"}, nil)
	s.repo.EXPECT().
		Create(mock.Anything, mock.MatchedBy(func(dm repository.Deskmat) bool {
			return dm.ID != "" && dm.Brand == "Omnitype" && *dm.Material == "Rough" && *dm.KeycapSetID == "ks1"
		})).
		RunAndReturn(func(_ context.Context, dm repository.Deskmat) (*repository.Deskmat, error) {
			dm.UserID = "alice"
			return &dm, nil
		})

	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","material":"Rough","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusCreated, rec.Code)
	var got api.Deskmat
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.NotEmpty(got.Id)
	s.Equal(&api.KeycapSetRef{Id: "ks1", Brand: "GMK", Name: "Olivia"}, got.KeycapSet)
}

func (s *CreateDeskmatSuite) TestUnknownKeycapSet_Returns400() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal([]problem.InvalidParam{{Name: "keycap_set_id", Reason: "does not reference a keycap set in your collection"}}, s.invalidParams(rec))
}

func (s *CreateDeskmatSuite) TestUnapprovedMaterial_Returns400() {
	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","material":"Plywood","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal("material", s.invalidParams(rec)[0].Name)
}

func (s *CreateDeskmatSuite) TestDeliveryBeforeOrder_Returns400() {
	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","visibility":"public","purchase":{"order_date":"2026-03-01","delivery_date":"2026-02-01"}}`)

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Equal("purchase.delivery_date", s.invalidParams(rec)[0].Name)
}

func (s *CreateDeskmatSuite) TestKeycapSetReadError_Returns500() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusInternalServerError, rec.Code)
}

func (s *CreateDeskmatSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx(), `{"brand":"Omnitype","name":"Deskpad","visibility":"public"}`).Code)
}

func (s *CreateDeskmatSuite) TestInvalidBody_Returns400() {
	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), `{`).Code)
}

func (s *CreateDeskmatSuite) TestRepositoryError_Returns500() {
	s.repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","visibility":"public"}`).Code)
}

type UpdateDeskmatSuite struct {
	deskmatHandlerSuite
	syncer *ipmocks.MockSyncer
}

func (s *UpdateDeskmatSuite) SetupTest() {
	s.deskmatHandlerSuite.SetupTest()
	s.syncer = ipmocks.NewMockSyncer(s.T())
}

func (s *UpdateDeskmatSuite) expectSync() {
	s.syncer.EXPECT().Sync(mock.Anything, imagepublish.Item{Entity: imagekey.Deskmat, OwnerID: "alice", ID: "dm1"}).Return(nil)
}

func TestUpdateDeskmatSuite(t *testing.T) {
	suite.Run(t, new(UpdateDeskmatSuite))
}

func (s *UpdateDeskmatSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	UpdateDeskmat(s.repo, s.keycapSets, s.syncer, s.mapper())(rec, s.request(ctx, http.MethodPut, body, "deskmatId", "dm1"))
	return rec
}

func (s *UpdateDeskmatSuite) TestSucceeds() {
	s.expectSync()

	s.repo.EXPECT().
		Update(mock.Anything, mock.MatchedBy(func(dm repository.Deskmat) bool { return dm.ID == "dm1" && dm.Name == "Renamed" })).
		Return(&repository.Deskmat{UserID: "alice", ID: "dm1", Name: "Renamed"}, nil)

	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Renamed","visibility":"private"}`)

	s.Equal(http.StatusOK, rec.Code)
}

func (s *UpdateDeskmatSuite) TestUnknownKeycapSet_Returns400() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	rec := s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","keycap_set_id":"ks1","visibility":"public"}`)

	s.Equal(http.StatusBadRequest, rec.Code)
}

func (s *UpdateDeskmatSuite) TestNotFound_Returns404() {
	s.repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx(), `{"brand":"Omnitype","name":"Deskpad","visibility":"public"}`).Code)
}

func (s *UpdateDeskmatSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx(), `{"brand":"Omnitype","name":"Deskpad","visibility":"public"}`).Code)
}

type DeleteDeskmatSuite struct {
	deskmatHandlerSuite
}

func TestDeleteDeskmatSuite(t *testing.T) {
	suite.Run(t, new(DeleteDeskmatSuite))
}

func (s *DeleteDeskmatSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	DeleteDeskmat(s.repo, s.images)(rec, s.request(ctx, http.MethodDelete, "", "deskmatId", "dm1"))
	return rec
}

func (s *DeleteDeskmatSuite) TestDeletes() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(&repository.Deskmat{ID: "dm1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "dm1").Return(nil)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatSuite) TestDeleteFails_Returns500() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, errors.New("boom"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatSuite) TestAlreadyGone_Returns204() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}

type AddDeskmatImageSuite struct {
	deskmatHandlerSuite

	uploads *mocks.MockUploadCounter
}

func TestAddDeskmatImageSuite(t *testing.T) {
	suite.Run(t, new(AddDeskmatImageSuite))
}

func (s *AddDeskmatImageSuite) SetupTest() {
	s.deskmatHandlerSuite.SetupTest()
	s.uploads = mocks.NewMockUploadCounter(s.T())
}

func (s *AddDeskmatImageSuite) expectDeskmat(images int) {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: gallery[repository.DeskmatImageEntry](images)}, nil)
}

func (s *AddDeskmatImageSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	body := `{"content_type":"image/webp","size_bytes":524288}`
	AddDeskmatImage(s.repo, s.images, uploadlimit.New(s.uploads, 500))(rec, s.request(ctx, http.MethodPost, body, "deskmatId", "dm1"))
	return rec
}

func (s *AddDeskmatImageSuite) TestSucceeds() {
	s.expectDeskmat(0)
	reserved := expectUploadReserved(s.uploads)
	presigned := s.images.EXPECT().
		PresignPut(mock.Anything, mock.MatchedBy(func(key repository.DeskmatImageKey) bool {
			return strings.HasPrefix(string(key), "deskmats/alice/dm1/images/")
		}), "image/webp", int64(524288)).
		Return("https://example.com/put", nil).
		NotBefore(reserved)
	s.repo.EXPECT().
		AddImage(mock.Anything, "dm1", mock.MatchedBy(func(img repository.DeskmatImage) bool { return img.ImageID != "" })).
		Return(nil).
		NotBefore(presigned)

	rec := s.serve(s.ownerCtx())

	s.Equal(http.StatusCreated, rec.Code)
	var got api.GalleryImageUpload
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.NotEmpty(got.ImageId)
	s.Equal("https://example.com/put", got.UploadUrl)
}

func (s *AddDeskmatImageSuite) TestImageLimitReached_Returns409() {
	s.expectDeskmat(0)
	expectUploadReserved(s.uploads)
	s.images.EXPECT().PresignPut(mock.Anything, mock.Anything, "image/webp", int64(524288)).Return("https://example.com/put", nil)
	s.repo.EXPECT().AddImage(mock.Anything, "dm1", mock.Anything).Return(fmt.Errorf("adding: %w", repository.ErrImageLimitReached))

	s.Equal(http.StatusConflict, s.serve(s.ownerCtx()).Code)
}

func (s *AddDeskmatImageSuite) TestDeskmatNotFound_Returns404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx()).Code)
}

func (s *AddDeskmatImageSuite) TestGalleryFull_Returns409() {
	s.expectDeskmat(repository.MaxImagesPerItem)

	s.Equal(http.StatusConflict, s.serve(s.ownerCtx()).Code)
}

func (s *AddDeskmatImageSuite) TestNotOwner_Returns404() {
	s.Equal(http.StatusNotFound, s.serve(s.otherCtx()).Code)
}

type DeleteDeskmatImageSuite struct {
	deskmatHandlerSuite
}

func TestDeleteDeskmatImageSuite(t *testing.T) {
	suite.Run(t, new(DeleteDeskmatImageSuite))
}

func (s *DeleteDeskmatImageSuite) serve(ctx context.Context) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	DeleteDeskmatImage(s.repo, s.images)(rec, s.request(ctx, http.MethodDelete, "", "deskmatId", "dm1", "imageId", "front"))
	return rec
}

func (s *DeleteDeskmatImageSuite) TestDeletesObjectThenEntry() {
	key := repository.DeskmatImageKey("deskmats/alice/dm1/images/front")
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: map[string]repository.DeskmatImageEntry{"front": {Path: key}}}, nil)
	deleted := s.images.EXPECT().Delete(mock.Anything, key).Return(nil).Call
	s.repo.EXPECT().DeleteImage(mock.Anything, "dm1", "front").Return(&key, nil).NotBefore(deleted)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatImageSuite) TestImageAbsent_Returns204WithoutDeleting() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(&repository.Deskmat{ID: "dm1"}, nil)

	s.Equal(http.StatusNoContent, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatImageSuite) TestObjectDeleteFails_Returns500_KeepsEntry() {
	key := repository.DeskmatImageKey("deskmats/alice/dm1/images/front")
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: map[string]repository.DeskmatImageEntry{"front": {Path: key}}}, nil)
	s.images.EXPECT().Delete(mock.Anything, key).Return(errors.New("s3 unavailable"))

	s.Equal(http.StatusInternalServerError, s.serve(s.ownerCtx()).Code)
}

func (s *DeleteDeskmatImageSuite) TestDeskmatNotFound_Returns404() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, repository.ErrNotFound)

	s.Equal(http.StatusNotFound, s.serve(s.ownerCtx()).Code)
}
