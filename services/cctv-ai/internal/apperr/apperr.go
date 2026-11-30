// Package apperr defines the error kinds the API maps to HTTP status codes.
package apperr

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound: the camera or station is not in the catalog.
	ErrNotFound = errors.New("not found")
	// ErrUpstream: a public site failed, timed out or answered with something
	// unusable. Recoverable: retry later or use a cached frame.
	ErrUpstream = errors.New("upstream unavailable")
	// ErrBadRequest: the caller's input is invalid.
	ErrBadRequest = errors.New("bad request")
)

// Upstream wraps err as an upstream failure for the named source.
func Upstream(source string, err error) error {
	return fmt.Errorf("%w: %s: %v", ErrUpstream, source, err)
}

// Upstreamf builds an upstream failure from a message.
func Upstreamf(source, format string, args ...any) error {
	return fmt.Errorf("%w: %s: %s", ErrUpstream, source, fmt.Sprintf(format, args...))
}
