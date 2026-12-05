package dynamo

import (
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
)

var errInvalidMapKey = errors.New("id can't be used as a map key")

// mapKey is the path to key within the map attribute attr. key is never
// split on '.', and ok is false when key holds '[' or ']', which the
// expression builder would read as a list index.
func mapKey(attr, key string) (path expression.NameBuilder, ok bool) {
	if key == "" || strings.ContainsAny(key, "[]") {
		return expression.NameBuilder{}, false
	}
	return expression.Name(attr).AppendName(expression.NameNoDotSplit(key)), true
}

// field is the path to name within a map entry from mapKey.
func field(entry expression.NameBuilder, name string) expression.NameBuilder {
	return entry.AppendName(expression.Name(name))
}

func setOrRemovePtr[T any](update expression.UpdateBuilder, name string, v *T) expression.UpdateBuilder {
	return setOrRemoveName(update, expression.Name(name), v)
}

func setOrRemoveSlice[S ~[]E, E any](update expression.UpdateBuilder, name string, v S) expression.UpdateBuilder {
	if len(v) == 0 {
		return update.Remove(expression.Name(name))
	}
	return update.Set(expression.Name(name), expression.Value(v))
}

// setOrRemoveName SETs name to *v, or REMOVEs it when v is nil.
func setOrRemoveName[T any](update expression.UpdateBuilder, name expression.NameBuilder, v *T) expression.UpdateBuilder {
	if v == nil {
		return update.Remove(name)
	}
	return update.Set(name, expression.Value(*v))
}
