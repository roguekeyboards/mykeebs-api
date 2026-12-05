package log

import (
	"context"
	"log/slog"
)

// Structured logging field names.
const (
	Error           = "error"
	KeyboardID      = "keyboard_id"
	KeyboardPlateID = "keyboard_plate_id"
	KeyboardPCBID   = "keyboard_pcb_id"
	SwitchID        = "switch_id"
	ECPartID        = "ec_part_id"
	DeskmatID       = "deskmat_id"
	ArtisanID       = "artisan_id"
	KeycapSetID     = "keycap_set_id"
	KeycapKitID     = "keycap_kit_id"
	BuildID         = "build_id"
	ProfileID       = "profile_id"
	OwnerID         = "owner_id"
	Visibility      = "visibility"
)

type loggerKey struct{}

// New returns a base logger with no request-specific fields yet.
func New() *slog.Logger {
	return slog.Default()
}

// WithRequestID returns l with a request_id field added.
func WithRequestID(l *slog.Logger, requestID string) *slog.Logger {
	return l.With("request_id", requestID)
}

// WithUserID returns l with a user_id field added.
func WithUserID(l *slog.Logger, userID string) *slog.Logger {
	return l.With("user_id", userID)
}

// WithLogger returns a context carrying l as the request-scoped logger.
func WithLogger(c context.Context, l *slog.Logger) context.Context {
	return context.WithValue(c, loggerKey{}, l)
}

// FromContext returns the request-scoped logger stored by WithLogger, or the
// default logger if none is present (e.g. outside a request, in tests).
func FromContext(c context.Context) *slog.Logger {
	if l, ok := c.Value(loggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// DeniedRead logs, at Info, a read that visibility denied.
func DeniedRead(c context.Context, resource, ownerID, visibility, idKey, idValue string) {
	FromContext(c).Info("read denied by visibility, reporting as not found",
		"resource", resource,
		idKey, idValue,
		OwnerID, ownerID,
		Visibility, visibility,
	)
}
