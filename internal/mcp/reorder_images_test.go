package mcp

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type ReorderImagesSuite struct {
	suite.Suite

	newTool func(t *testing.T) (func(imageIDs []string) error, *mock.Mock)
}

func TestReorderImagesSuite(t *testing.T) {
	for name, newTool := range map[string]func(t *testing.T) (func([]string) error, *mock.Mock){
		"keyboard": func(t *testing.T) (func([]string) error, *mock.Mock) {
			repo := mocks.NewMockKeyboardRepository(t)
			return func(ids []string) error {
				_, _, err := handleReorderKeyboardImages(repo)(callerContext(t), nil, schema.ReorderKeyboardImagesInput{KeyboardID: "item1", ImageIDs: ids})
				return err
			}, &repo.Mock
		},
		"build": func(t *testing.T) (func([]string) error, *mock.Mock) {
			repo := mocks.NewMockBuildRepository(t)
			return func(ids []string) error {
				_, _, err := handleReorderBuildImages(repo)(callerContext(t), nil, schema.ReorderBuildImagesInput{BuildID: "item1", ImageIDs: ids})
				return err
			}, &repo.Mock
		},
		"deskmat": func(t *testing.T) (func([]string) error, *mock.Mock) {
			repo := mocks.NewMockDeskmatRepository(t)
			return func(ids []string) error {
				_, _, err := handleReorderDeskmatImages(repo)(callerContext(t), nil, schema.ReorderDeskmatImagesInput{DeskmatID: "item1", ImageIDs: ids})
				return err
			}, &repo.Mock
		},
	} {
		t.Run(name, func(t *testing.T) {
			suite.Run(t, &ReorderImagesSuite{newTool: newTool})
		})
	}
}

func (s *ReorderImagesSuite) TestRepositoryResult_MapsToToolError() {
	for name, tc := range map[string]struct{ err, want error }{
		"reordered":      {nil, nil},
		"item missing":   {repository.ErrNotFound, errMutationNotFound},
		"images changed": {repository.ErrMutationConflict, errImagesChanged},
		"other error":    {errors.New("boom"), errMutationFailed},
	} {
		call, repo := s.newTool(s.T())
		repo.On("ReorderImages", mock.Anything, "item1", []string{"b", "a"}).Return(tc.err).Once()

		s.Equal(tc.want, call([]string{"b", "a"}), name)
	}
}
