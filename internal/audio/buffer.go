// Package audio defines Buffer, the in-memory representation of decoded
// audio shared by every part of Snip (decoders, DSP, playback, export).
package audio

import (
	"errors"
	"fmt"
	"time"
)

// MaxChannels is the largest channel count Snip accepts (7.1 surround).
const MaxChannels = 8

var (
	// ErrInvalidBuffer is returned (wrapped) by Validate when a Buffer's
	// fields are inconsistent.
	ErrInvalidBuffer = errors.New("audio: invalid buffer")
	// ErrOutOfRange is returned (wrapped) when a frame range lies outside
	// the buffer.
	ErrOutOfRange = errors.New("audio: range out of bounds")
)

// Buffer holds decoded PCM audio as interleaved float32 samples.
//
// Samples are in the range [-1, 1]. For stereo the layout is L0 R0 L1 R1 ...;
// the sample for frame f, channel c is Samples[f*Channels+c].
type Buffer struct {
	Samples    []float32
	SampleRate int
	Channels   int
}

// Frames returns the number of frames (samples per channel) in the buffer.
func (b *Buffer) Frames() int {
	if b.Channels <= 0 {
		return 0
	}
	return len(b.Samples) / b.Channels
}

// Duration returns the playing time of the buffer.
func (b *Buffer) Duration() time.Duration {
	if b.SampleRate <= 0 {
		return 0
	}
	frames := b.Frames()
	return time.Duration(frames) * time.Second / time.Duration(b.SampleRate)
}

// Validate reports whether the buffer's fields are consistent.
// It returns an error wrapping ErrInvalidBuffer if not.
func (b *Buffer) Validate() error {
	if b.SampleRate <= 0 {
		return fmt.Errorf("%w: sample rate %d", ErrInvalidBuffer, b.SampleRate)
	}
	if b.Channels <= 0 || b.Channels > MaxChannels {
		return fmt.Errorf("%w: channels %d", ErrInvalidBuffer, b.Channels)
	}
	if len(b.Samples)%b.Channels != 0 {
		return fmt.Errorf("%w: samples length %d not divisible by channels %d", ErrInvalidBuffer, len(b.Samples), b.Channels)
	}
	return nil
}

// Slice returns a Buffer covering frames [start, end) that shares memory
// with b. It returns an error wrapping ErrOutOfRange if the range is invalid.
func (b *Buffer) Slice(start, end int) (*Buffer, error) {
	if start < 0 || end > b.Frames() || start > end {
		return nil, fmt.Errorf("%w: frames [%d, %d) of %d", ErrOutOfRange, start, end, b.Frames())
	}
	lo := start * b.Channels
	hi := end * b.Channels
	return &Buffer{
		Samples:    b.Samples[lo:hi:hi],
		SampleRate: b.SampleRate,
		Channels:   b.Channels,
	}, nil
}
