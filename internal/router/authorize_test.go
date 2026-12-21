package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type AuthorizeRouteSuite struct {
	suite.Suite

	handler http.Handler
}

func TestAuthorizeRouteSuite(t *testing.T) {
	suite.Run(t, new(AuthorizeRouteSuite))
}

func (s *AuthorizeRouteSuite) SetupTest() {
	s.handler = New(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		"https://auth.example.com", "public-token", "test")
}

func (s *AuthorizeRouteSuite) serve(method string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, httptest.NewRequestWithContext(s.T().Context(), method, "/authorize", nil))
	return rec
}

func (s *AuthorizeRouteSuite) TestHead_Returns200() {
	s.Equal(http.StatusOK, s.serve(http.MethodHead).Code)
}

func (s *AuthorizeRouteSuite) TestPost_Returns405() {
	rec := s.serve(http.MethodPost)

	s.Equal(http.StatusMethodNotAllowed, rec.Code)
	s.Equal("GET, HEAD", rec.Header().Get("Allow"))
}
