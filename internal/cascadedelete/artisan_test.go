package cascadedelete_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type DeleteArtisanSuite struct {
	suite.Suite

	mockArtisans      *mocks.MockArtisanRepository
	mockBuilds        *mocks.MockBuildRepository
	mockBuildImages   *mocks.MockBuildImageStore
	mockArtisanImages *mocks.MockArtisanImageStore
	ctx               context.Context
}

func TestDeleteArtisanSuite(t *testing.T) {
	suite.Run(t, new(DeleteArtisanSuite))
}

func (s *DeleteArtisanSuite) SetupTest() {
	s.mockArtisans = mocks.NewMockArtisanRepository(s.T())
	s.mockBuilds = mocks.NewMockBuildRepository(s.T())
	s.mockBuildImages = mocks.NewMockBuildImageStore(s.T())
	s.mockArtisanImages = mocks.NewMockArtisanImageStore(s.T())
	s.ctx = s.T().Context()
}

func (s *DeleteArtisanSuite) TestBlock_NoReferencingBuilds_DeletesArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return(nil, nil)
	s.mockArtisans.EXPECT().
		Get(s.ctx, "alice", "a1").
		Return(&repository.Artisan{ID: "a1"}, nil)
	s.mockArtisans.EXPECT().
		Delete(s.ctx, "a1").
		Return(nil)

	result, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteBlock,
	)

	s.Require().NoError(err)
	s.Empty(result.DeletedBuildIDs)
}

func (s *DeleteArtisanSuite) TestBlock_ArtisanHadImage_DeletesFromS3BeforeDB() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return(nil, nil)
	key := repository.ArtisanImageKey("artisans/alice/p1/image/up1")
	s.mockArtisans.EXPECT().
		Get(s.ctx, "alice", "a1").
		Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	s.mockArtisanImages.EXPECT().
		Delete(s.ctx, key).
		Return(nil)
	s.mockArtisans.EXPECT().
		Delete(s.ctx, "a1").
		Return(nil)

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteBlock,
	)

	s.Require().NoError(err)
}

func (s *DeleteArtisanSuite) TestBlock_ImageDeleteFails_ReturnsErrorWithoutDeletingArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return(nil, nil)
	key := repository.ArtisanImageKey("artisans/alice/p1/image/up1")
	s.mockArtisans.EXPECT().
		Get(s.ctx, "alice", "a1").
		Return(&repository.Artisan{ID: "a1", ImagePath: &key}, nil)
	s.mockArtisanImages.EXPECT().
		Delete(s.ctx, key).
		Return(errors.New("s3 unavailable"))

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteBlock,
	)

	s.Require().Error(err)
}

func (s *DeleteArtisanSuite) TestBlock_ReferencingBuilds_ReturnsBlockedError_DeletesNothing() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return([]string{"build-1", "build-2"}, nil)

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteBlock,
	)

	s.Require().ErrorIs(err, cascadedelete.ErrBlocked)

	var blocked *cascadedelete.BlockedError
	s.Require().ErrorAs(err, &blocked)
	s.ElementsMatch([]string{"build-1", "build-2"}, blocked.BuildIDs)

}

func (s *DeleteArtisanSuite) TestCascade_NoReferencingBuilds_DeletesOnlyArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return(nil, nil)
	s.mockArtisans.EXPECT().
		Get(s.ctx, "alice", "a1").
		Return(&repository.Artisan{ID: "a1"}, nil)
	s.mockArtisans.EXPECT().
		Delete(s.ctx, "a1").
		Return(nil)

	result, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteCascade,
	)

	s.Require().NoError(err)
	s.Empty(result.DeletedBuildIDs)
}

func (s *DeleteArtisanSuite) TestCascade_ReferencingBuilds_DeletesEachBuildImagesThenBuildThenArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return([]string{"build-1", "build-2"}, nil)
	s.mockBuilds.EXPECT().
		Get(s.ctx, "alice", "build-1").
		Return(&repository.Build{ID: "build-1", Images: repository.BuildImagesMap([]repository.BuildImage{
			{ImageID: "img1", Path: "builds/alice/build-1/images/img1"},
		})}, nil)
	s.mockBuildImages.EXPECT().
		DeleteBuildImage(s.ctx, repository.BuildImageKey("builds/alice/build-1/images/img1")).
		Return(nil)
	s.mockBuilds.EXPECT().
		Delete(s.ctx, "build-1").
		Return(nil)
	s.mockBuilds.EXPECT().
		Get(s.ctx, "alice", "build-2").
		Return(&repository.Build{ID: "build-2"}, nil)
	s.mockBuilds.EXPECT().
		Delete(s.ctx, "build-2").
		Return(nil)
	s.mockArtisans.EXPECT().
		Get(s.ctx, "alice", "a1").
		Return(&repository.Artisan{ID: "a1"}, nil)
	s.mockArtisans.EXPECT().
		Delete(s.ctx, "a1").
		Return(nil)

	result, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteCascade,
	)

	s.Require().NoError(err)
	s.ElementsMatch([]string{"build-1", "build-2"}, result.DeletedBuildIDs)
}

func (s *DeleteArtisanSuite) TestCascade_BuildImageDeleteFails_ReturnsErrorWithoutDeletingBuildOrArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return([]string{"build-1"}, nil)
	s.mockBuilds.EXPECT().
		Get(s.ctx, "alice", "build-1").
		Return(&repository.Build{ID: "build-1", Images: repository.BuildImagesMap([]repository.BuildImage{
			{ImageID: "img1", Path: "builds/alice/build-1/images/img1"},
		})}, nil)
	s.mockBuildImages.EXPECT().
		DeleteBuildImage(s.ctx, repository.BuildImageKey("builds/alice/build-1/images/img1")).
		Return(errors.New("s3 unavailable"))

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteCascade,
	)

	s.Require().Error(err)
}

func (s *DeleteArtisanSuite) TestCascade_BuildDeleteFails_ReturnsErrorWithoutDeletingArtisan() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return([]string{"build-1"}, nil)
	s.mockBuilds.EXPECT().
		Get(s.ctx, "alice", "build-1").
		Return(&repository.Build{ID: "build-1"}, nil)
	s.mockBuilds.EXPECT().
		Delete(s.ctx, "build-1").
		Return(errors.New("dynamo unavailable"))

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteCascade,
	)

	s.Require().Error(err)
}

func (s *DeleteArtisanSuite) TestUnknownOnDelete_ReturnsError_CallsNothing() {
	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDelete("bogus"),
	)

	s.Require().Error(err)
}

func (s *DeleteArtisanSuite) TestFindReferencingBuildsFails_ReturnsError() {
	s.mockBuilds.EXPECT().
		FindBuildsReferencingArtisan(s.ctx, "alice", "a1").
		Return(nil, errors.New("query failed"))

	_, err := cascadedelete.DeleteArtisan(
		s.ctx, s.mockArtisans, s.mockBuilds, s.mockBuildImages, s.mockArtisanImages,
		"alice", "a1", cascadedelete.OnDeleteBlock,
	)

	s.Require().Error(err)
	s.Require().NotErrorIs(err, cascadedelete.ErrBlocked)
}
