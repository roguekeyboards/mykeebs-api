package handlers

import (
	"strconv"

	"github.com/stretchr/testify/mock"

	"github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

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
