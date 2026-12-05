package builddelete_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/builddelete"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type DeleteSuite struct {
	suite.Suite

	repo   *mocks.MockBuildRepository
	images *mocks.MockBuildImageStore
}

func TestDeleteSuite(t *testing.T) {
	suite.Run(t, new(DeleteSuite))
}

func (s *DeleteSuite) SetupTest() {
	s.repo = mocks.NewMockBuildRepository(s.T())
	s.images = mocks.NewMockBuildImageStore(s.T())
}

func (s *DeleteSuite) delete() error {
	return builddelete.Delete(s.T().Context(), s.repo, s.images, "alice", "b1")
}

func (s *DeleteSuite) withImages() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "b1").
		Return(&repository.Build{ID: "b1", Images: repository.BuildImagesMap([]repository.BuildImage{
			{ImageID: "front", Path: "builds/alice/b1/images/front"},
			{ImageID: "back", Path: "builds/alice/b1/images/back"},
		})}, nil)
}

func (s *DeleteSuite) TestDeletesImagesThenBuild() {
	s.withImages()
	front := s.images.EXPECT().DeleteBuildImage(mock.Anything, repository.BuildImageKey("builds/alice/b1/images/front")).Return(nil).Call
	back := s.images.EXPECT().DeleteBuildImage(mock.Anything, repository.BuildImageKey("builds/alice/b1/images/back")).Return(nil).Call
	s.repo.EXPECT().Delete(mock.Anything, "b1").Return(nil).NotBefore(front, back)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestImageDeleteFails_KeepsBuild() {
	s.withImages()
	s.images.EXPECT().DeleteBuildImage(mock.Anything, mock.Anything).Return(errors.New("s3 unavailable"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestAlreadyGone_Succeeds() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "b1").Return(nil, repository.ErrNotFound)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestGoneBeforeRecordDelete_Succeeds() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "b1").Return(&repository.Build{ID: "b1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "b1").Return(repository.ErrNotFound)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestGetFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "b1").Return(nil, errors.New("boom"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestRecordDeleteConflict_WrapsErrMutationConflict() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "b1").Return(&repository.Build{ID: "b1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "b1").Return(fmt.Errorf("tx: %w", repository.ErrMutationConflict))

	s.Require().ErrorIs(s.delete(), repository.ErrMutationConflict)
}
