// Package decode reads audio files into an audio.Buffer.
package decode

import "errors"

var (
	// ErrUnsupported is returned (wrapped) for files that are valid but use
	// a format or feature that Snip cannot read.
	ErrUnsupported = errors.New("decode: unsupported format")
	// ErrCorrupt is returned (wrapped) for files that are damaged or malformed.
	ErrCorrupt = errors.New("decode: corrupt file")
)
