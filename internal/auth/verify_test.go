package auth

import (
	"errors"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/auth/mocks"
)

type VerifyTokenSuite struct {
	suite.Suite

	mockVerifier *mocks.MockTokenVerifier
	verifier     *Verifier
}

func TestVerifyTokenSuite(t *testing.T) {
	suite.Run(t, new(VerifyTokenSuite))
}

func (s *VerifyTokenSuite) SetupTest() {
	s.mockVerifier = mocks.NewMockTokenVerifier(s.T())
	s.verifier = &Verifier{verifier: s.mockVerifier, audience: "expected-audience"}
}

func (s *VerifyTokenSuite) TestValidToken_AudienceMatches_Succeeds() {
	s.mockVerifier.EXPECT().
		Verify(mock.Anything, "raw-token").
		Return(&oidc.IDToken{Subject: "user-123", Audience: []string{"expected-audience"}}, nil)

	claims, err := s.verifier.VerifyToken(s.T().Context(), "raw-token")

	s.Require().NoError(err)
	s.Equal("user-123", claims.Subject)
}

func (s *VerifyTokenSuite) TestValidToken_AudienceMismatches_Rejected() {
	s.mockVerifier.EXPECT().
		Verify(mock.Anything, "raw-token").
		Return(&oidc.IDToken{Subject: "user-123", Audience: []string{"someone-else"}}, nil)

	claims, err := s.verifier.VerifyToken(s.T().Context(), "raw-token")

	s.Require().Error(err)
	s.Nil(claims)
}

func (s *VerifyTokenSuite) TestInvalidToken_Rejected() {
	s.mockVerifier.EXPECT().
		Verify(mock.Anything, "bad-token").
		Return(nil, errors.New("oidc: token is expired"))

	claims, err := s.verifier.VerifyToken(s.T().Context(), "bad-token")

	s.Require().Error(err)
	s.Nil(claims)
}

type fakeToken struct {
	aud []string
	sub string
}

func (f fakeToken) audience() []string { return f.aud }
func (f fakeToken) subject() string    { return f.sub }

func (s *VerifyTokenSuite) TestCheckAudience_AudContainsExpected_Succeeds() {
	err := s.verifier.checkAudience(fakeToken{aud: []string{"expected-audience"}})

	s.NoError(err)
}

func (s *VerifyTokenSuite) TestCheckAudience_AudIsMultiValueContainingExpected_Succeeds() {
	err := s.verifier.checkAudience(fakeToken{aud: []string{"someone-else", "expected-audience"}})

	s.NoError(err)
}

func (s *VerifyTokenSuite) TestCheckAudience_AudDoesNotContainExpected_Rejected() {
	err := s.verifier.checkAudience(fakeToken{aud: []string{"someone-else"}})

	s.Error(err)
}

func (s *VerifyTokenSuite) TestCheckAudience_AudEmpty_Rejected() {
	err := s.verifier.checkAudience(fakeToken{})

	s.Error(err)
}
