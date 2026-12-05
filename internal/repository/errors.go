package repository

import (
	"errors"
)

// ErrNotFound is returned when the requested item does not exist.
var ErrNotFound = errors.New("not found")

// ErrAlreadyExists is returned when a create targets an item that already
// exists.
var ErrAlreadyExists = errors.New("already exists")

// ErrUsernameTaken is returned when the requested username belongs to a
// different user.
var ErrUsernameTaken = errors.New("username taken")

// ErrMutationConflict is returned when a write keeps losing to concurrent
// writers, or finds its item changed since it was read.
var ErrMutationConflict = errors.New("mutation conflict: too many concurrent writers")

// ErrNoUserID is returned when
// [github.com/roguekeyboards/mykeebs-api/internal/ctx.UserID] finds no user
// ID in ctx.
var ErrNoUserID = errors.New("no user id in context")

// ErrInvalidCursor is returned when a pagination cursor is malformed or was
// minted for a different query.
var ErrInvalidCursor = errors.New("invalid pagination cursor")

// ErrImageLimitReached is returned when adding an image to an item that
// already has MaxImagesPerItem images.
var ErrImageLimitReached = errors.New("image limit reached")
