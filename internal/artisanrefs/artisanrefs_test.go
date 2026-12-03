package artisanrefs_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/artisanrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type ValidateReferencesSuite struct {
	suite.Suite

	keycapSets *mocks.MockKeycapSetRepository
}

func TestValidateReferencesSuite(t *testing.T) {
	suite.Run(t, new(ValidateReferencesSuite))
}

func (s *ValidateReferencesSuite) SetupTest() {
	s.keycapSets = mocks.NewMockKeycapSetRepository(s.T())
}

func (s *ValidateReferencesSuite) validate(a repository.Artisan) ([]buildrefs.FieldError, error) {
	return artisanrefs.ValidateReferences(s.T().Context(), "alice", a, s.keycapSets)
}

func (s *ValidateReferencesSuite) TestNoKeycapSet_NoLookup() {
	fieldErrs, err := s.validate(repository.Artisan{})

	s.Require().NoError(err)
	s.Empty(fieldErrs)
}

func (s *ValidateReferencesSuite) TestOwnedKeycapSet_Succeeds() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(&repository.KeycapSet{ID: "ks1"}, nil)

	fieldErrs, err := s.validate(repository.Artisan{KeycapSetID: new("ks1")})

	s.Require().NoError(err)
	s.Empty(fieldErrs)
}

func (s *ValidateReferencesSuite) TestMissingKeycapSet_ReturnsFieldError() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, repository.ErrNotFound)

	fieldErrs, err := s.validate(repository.Artisan{KeycapSetID: new("ks1")})

	s.Require().NoError(err)
	s.Equal([]buildrefs.FieldError{{
		Field: "keycap_set_id", Value: "ks1", Reason: "does not reference a keycap set in your collection",
	}}, fieldErrs)
}

func (s *ValidateReferencesSuite) TestRepositoryError_Propagates() {
	s.keycapSets.EXPECT().Get(mock.Anything, "alice", "ks1").Return(nil, errors.New("boom"))

	_, err := s.validate(repository.Artisan{KeycapSetID: new("ks1")})

	s.Require().Error(err)
}
