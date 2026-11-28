package deskmatdelete_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/deskmatdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type DeleteSuite struct {
	suite.Suite

	repo   *mocks.MockDeskmatRepository
	images *mocks.MockDeskmatImageStore
}

func TestDeleteSuite(t *testing.T) {
	suite.Run(t, new(DeleteSuite))
}

func (s *DeleteSuite) SetupTest() {
	s.repo = mocks.NewMockDeskmatRepository(s.T())
	s.images = mocks.NewMockDeskmatImageStore(s.T())
}

func (s *DeleteSuite) delete() error {
	return deskmatdelete.Delete(s.T().Context(), s.repo, s.images, "alice", "dm1")
}

func (s *DeleteSuite) withImages() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").
		Return(&repository.Deskmat{ID: "dm1", Images: repository.DeskmatImagesMap([]repository.DeskmatImage{
			{ImageID: "front", Path: "deskmats/alice/dm1/images/front"},
			{ImageID: "back", Path: "deskmats/alice/dm1/images/back"},
		})}, nil)
}

func (s *DeleteSuite) TestDeletesImagesThenDeskmat() {
	s.withImages()
	front := s.images.EXPECT().Delete(mock.Anything, repository.DeskmatImageKey("deskmats/alice/dm1/images/front")).Return(nil).Call
	back := s.images.EXPECT().Delete(mock.Anything, repository.DeskmatImageKey("deskmats/alice/dm1/images/back")).Return(nil).Call
	s.repo.EXPECT().Delete(mock.Anything, "dm1").Return(nil).NotBefore(front, back)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestImageDeleteFails_KeepsDeskmat() {
	s.withImages()
	s.images.EXPECT().Delete(mock.Anything, mock.Anything).Return(errors.New("s3 unavailable"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestAlreadyGone_Succeeds() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, repository.ErrNotFound)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestGetFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(nil, errors.New("boom"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestRecordDeleteFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "dm1").Return(&repository.Deskmat{ID: "dm1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "dm1").Return(errors.New("boom"))

	s.Require().Error(s.delete())
}
