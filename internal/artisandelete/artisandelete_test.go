package artisandelete_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/artisandelete"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type DeleteSuite struct {
	suite.Suite

	repo   *mocks.MockArtisanRepository
	images *mocks.MockArtisanImageStore
}

func TestDeleteSuite(t *testing.T) {
	suite.Run(t, new(DeleteSuite))
}

func (s *DeleteSuite) SetupTest() {
	s.repo = mocks.NewMockArtisanRepository(s.T())
	s.images = mocks.NewMockArtisanImageStore(s.T())
}

func (s *DeleteSuite) delete() error {
	return artisandelete.Delete(s.T().Context(), s.repo, s.images, "alice", "a1")
}

func (s *DeleteSuite) withImage() {
	key := repository.ArtisanImageKey("artisans/alice/a1/image/up1")
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
}

func (s *DeleteSuite) TestDeletesImageThenArtisan() {
	s.withImage()
	img := s.images.EXPECT().Delete(mock.Anything, repository.ArtisanImageKey("artisans/alice/a1/image/up1")).Return(nil).Call
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil).NotBefore(img)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestNoImage_DeletesArtisan() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(nil)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestImageDeleteFails_KeepsArtisan() {
	s.withImage()
	s.images.EXPECT().Delete(mock.Anything, mock.Anything).Return(errors.New("s3 unavailable"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestAlreadyGone_Succeeds() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, repository.ErrNotFound)

	s.Require().NoError(s.delete())
}

func (s *DeleteSuite) TestGetFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(nil, errors.New("boom"))

	s.Require().Error(s.delete())
}

func (s *DeleteSuite) TestRecordDeleteFails_ReturnsError() {
	s.repo.EXPECT().Get(mock.Anything, "alice", "a1").Return(&repository.Artisan{ID: "a1"}, nil)
	s.repo.EXPECT().Delete(mock.Anything, "a1").Return(errors.New("boom"))

	s.Require().Error(s.delete())
}
