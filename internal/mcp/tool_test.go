package mcp

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/mock"

	ctxpkg "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

const (
	callerID = "caller-0001"
	otherID  = "other-0002"
)

// callerContext mimics what identityMiddleware puts on ctx for a verified
// caller, since these handlers run downstream of it.
func callerContext(t *testing.T) context.Context {
	t.Helper()

	return ctxpkg.WithUserID(t.Context(), callerID)
}

func expectUploadReserved(c *mocks.MockUploadCounter) *mock.Call {
	return c.EXPECT().Increment(mock.Anything, mock.Anything, int64(500), mock.Anything).Return(nil).Call
}

func gallery[E any](n int) map[string]E {
	m := make(map[string]E, n)
	for i := range n {
		var e E
		m[strconv.Itoa(i)] = e
	}
	return m
}
