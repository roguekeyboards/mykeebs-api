package schema_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ReorderImagesValidateSuite struct {
	suite.Suite
}

func TestReorderImagesValidateSuite(t *testing.T) {
	suite.Run(t, new(ReorderImagesValidateSuite))
}

func (s *ReorderImagesValidateSuite) TestInputs() {
	for idField, input := range map[string]func(id string, ids []string) validate.Validatable{
		"keyboard_id": func(id string, ids []string) validate.Validatable {
			return schema.ReorderKeyboardImagesInput{KeyboardID: id, ImageIDs: ids}
		},
		"build_id": func(id string, ids []string) validate.Validatable {
			return schema.ReorderBuildImagesInput{BuildID: id, ImageIDs: ids}
		},
		"deskmat_id": func(id string, ids []string) validate.Validatable {
			return schema.ReorderDeskmatImagesInput{DeskmatID: id, ImageIDs: ids}
		},
	} {
		count := []validate.FieldError{{Field: "image_ids", Reason: "must have between 1 and 10 ids"}}
		tooMany := make([]string, repository.MaxImagesPerItem+1)
		for i := range tooMany {
			tooMany[i] = string(rune('a' + i))
		}

		s.Empty(validate.Check(input("item1", []string{"b", "a"})), idField)
		s.Equal(count, validate.Check(input("item1", nil)), idField)
		s.Equal(count, validate.Check(input("item1", tooMany)), idField)
		s.Equal([]validate.FieldError{
			{Field: idField, Reason: "must not be blank"},
			{Field: "image_ids[1]", Reason: "must not be blank"},
			{Field: "image_ids[2]", Reason: "must not repeat an earlier id"},
		}, validate.Check(input("", []string{"a", " ", "a"})), idField)
	}
}
