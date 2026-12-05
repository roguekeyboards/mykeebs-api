package mcp

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
)

type FieldErrorsSuite struct {
	suite.Suite
}

func TestFieldErrorsSuite(t *testing.T) {
	suite.Run(t, new(FieldErrorsSuite))
}

func (s *FieldErrorsSuite) TestNone_ReturnsNil() {
	s.NoError(validateErrors(nil))
}

func (s *FieldErrorsSuite) TestJoinsEveryFieldError() {
	s.EqualError(validateErrors([]validate.FieldError{
		{Field: "brand", Reason: "must not be blank"},
		{Field: "name", Reason: "must not be blank"},
	}), "brand: must not be blank; name: must not be blank")
}

func (s *FieldErrorsSuite) TestBuildRefErrors_QuotesValue() {
	s.EqualError(buildRefErrors([]buildrefs.FieldError{
		{Field: "keyboard_id", Value: "kb-1", Reason: "does not reference a keyboard in your collection"},
		{Field: "switches", Reason: "must not be set for an EC build"},
	}), `keyboard_id: "kb-1" does not reference a keyboard in your collection; switches: must not be set for an EC build`)
}
