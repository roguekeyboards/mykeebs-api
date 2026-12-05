package dynamo

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// cursorEnvelope is the JSON payload base64-encoded into a cursor string.
// Idx and Pfx bind a cursor to the index and filter value it was minted
// under; both are empty for an unfiltered List.
type cursorEnvelope struct {
	Key map[string]string `json:"k,omitempty"`
	Idx string            `json:"idx,omitempty"`
	Pfx string            `json:"pfx,omitempty"`
}

// decodeCursor reverses encodeCursor, returning a nil key for an empty
// cursor.
func decodeCursor(cursor string) (key map[string]types.AttributeValue, idx, pfx string, err error) {
	if cursor == "" {
		return nil, "", "", nil //nolint:nilnil // no key is a valid, expected result
	}

	raw, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid cursor encoding: %w", err)
	}

	var env cursorEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, "", "", fmt.Errorf("invalid cursor contents: %w", err)
	}

	out := make(map[string]types.AttributeValue, len(env.Key))
	for k, v := range env.Key {
		out[k] = &types.AttributeValueMemberS{Value: v}
	}

	return out, env.Idx, env.Pfx, nil
}

// decodeOwnerCursor is decodeCursor for a List over ownerID's base-table
// partition: a cursor whose key isn't exactly {user_id: ownerID, id} is
// [repository.ErrInvalidCursor].
func decodeOwnerCursor(cursor, ownerID string) (key map[string]types.AttributeValue, pfx string, err error) {
	key, _, pfx, err = decodeCursor(cursor)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", repository.ErrInvalidCursor, err)
	}
	if len(key) == 0 {
		return nil, pfx, nil
	}

	userID, ok := key["user_id"].(*types.AttributeValueMemberS)
	_, hasID := key["id"]
	if len(key) != 2 || !ok || userID.Value != ownerID || !hasID {
		return nil, "", fmt.Errorf("%w: key is not a position in this owner's list", repository.ErrInvalidCursor)
	}

	return key, pfx, nil
}

// encodeCursor is decodeCursor's inverse. Every paginated key is
// string-valued, so it's stored as a plain map[string]string rather than
// attributevalue's type-tagged encoding.
func encodeCursor(key map[string]types.AttributeValue, idx, pfx string) (string, error) {
	if len(key) == 0 {
		return "", nil
	}

	plain := make(map[string]string, len(key))
	for k, v := range key {
		s, ok := v.(*types.AttributeValueMemberS)
		if !ok {
			return "", fmt.Errorf("unexpected non-string attribute %q in last evaluated key", k)
		}
		plain[k] = s.Value
	}

	raw, err := json.Marshal(cursorEnvelope{Key: plain, Idx: idx, Pfx: pfx})
	if err != nil {
		return "", fmt.Errorf("marshalling cursor: %w", err)
	}

	return base64.URLEncoding.EncodeToString(raw), nil
}
