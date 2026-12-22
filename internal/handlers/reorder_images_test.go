package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type ReorderImagesSuite struct {
	suite.Suite

	newHandler func(t *testing.T) (http.HandlerFunc, *mock.Mock)
	handler    http.HandlerFunc
	repo       *mock.Mock
}

func TestReorderImagesSuite(t *testing.T) {
	for name, newHandler := range map[string]func(t *testing.T) (http.HandlerFunc, *mock.Mock){
		"keyboard": func(t *testing.T) (http.HandlerFunc, *mock.Mock) {
			repo := mocks.NewMockKeyboardRepository(t)
			return ReorderKeyboardImages(repo), &repo.Mock
		},
		"build": func(t *testing.T) (http.HandlerFunc, *mock.Mock) {
			repo := mocks.NewMockBuildRepository(t)
			return ReorderBuildImages(repo), &repo.Mock
		},
		"deskmat": func(t *testing.T) (http.HandlerFunc, *mock.Mock) {
			repo := mocks.NewMockDeskmatRepository(t)
			return ReorderDeskmatImages(repo), &repo.Mock
		},
	} {
		t.Run(name, func(t *testing.T) {
			suite.Run(t, &ReorderImagesSuite{newHandler: newHandler})
		})
	}
}

func (s *ReorderImagesSuite) SetupTest() {
	s.handler, s.repo = s.newHandler(s.T())
}

func (s *ReorderImagesSuite) serve(ctx context.Context, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/images", strings.NewReader(body))
	req.SetPathValue("userId", "alice")
	for _, id := range []string{"keyboardId", "buildId", "deskmatId"} {
		req.SetPathValue(id, "item1")
	}
	rec := httptest.NewRecorder()
	s.handler(rec, req)
	return rec
}

func (s *ReorderImagesSuite) ownerCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "alice")
}

func (s *ReorderImagesSuite) TestRepositoryResult_MapsToStatus() {
	for name, tc := range map[string]struct {
		err  error
		want int
	}{
		"reordered":      {nil, http.StatusNoContent},
		"item missing":   {repository.ErrNotFound, http.StatusNotFound},
		"images changed": {repository.ErrMutationConflict, http.StatusConflict},
		"other error":    {errors.New("boom"), http.StatusInternalServerError},
	} {
		s.repo.On("ReorderImages", mock.Anything, "item1", []string{"b", "a"}).Return(tc.err).Once()

		s.Equal(tc.want, s.serve(s.ownerCtx(), `{"image_ids":["b","a"]}`).Code, name)
	}
}

func (s *ReorderImagesSuite) TestNotOwner_Returns404() {
	ctx := apictx.WithUserID(s.T().Context(), "bob")

	s.Equal(http.StatusNotFound, s.serve(ctx, `{"image_ids":["a"]}`).Code)
}

func (s *ReorderImagesSuite) TestInvalidBody_Returns400() {
	s.Equal(http.StatusBadRequest, s.serve(s.ownerCtx(), `{`).Code)
}
