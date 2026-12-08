package decode

import (
	"errors"
	"slices"
	"testing"

	"github.com/mewkiz/flac/frame"
)

// testFrame builds a decoded FLAC frame with one subframe per channel.
func testFrame(bits int, channels ...[]int32) *frame.Frame {
	f := &frame.Frame{Header: frame.Header{BitsPerSample: uint8(bits)}}
	for _, s := range channels {
		f.Subframes = append(f.Subframes, &frame.Subframe{Samples: s, NSamples: len(s)})
	}
	return f
}

func TestAppendFrame(t *testing.T) {
	tests := []struct {
		name     string
		start    []float32
		f        *frame.Frame
		channels int
		bits     int
		want     []float32
	}{
		{"mono 16-bit", nil, testFrame(16, []int32{0, 16384, -32768}), 1, 16,
			[]float32{0, 0.5, -1}},
		// Subframes hold one channel each; the buffer is interleaved L R L R.
		{"stereo interleaves", nil, testFrame(16, []int32{1 << 14, 1 << 13}, []int32{-1 << 14, -1 << 13}), 2, 16,
			[]float32{0.5, -0.5, 0.25, -0.25}},
		{"24-bit", nil, testFrame(24, []int32{1 << 22, -1 << 23}), 1, 24,
			[]float32{0.5, -1}},
		{"8-bit", nil, testFrame(8, []int32{64, -128}), 1, 8,
			[]float32{0.5, -1}},
		{"appends to what's there", []float32{0.125}, testFrame(16, []int32{16384}), 1, 16,
			[]float32{0.125, 0.5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := appendFrame(tt.start, tt.f, tt.channels, tt.bits)
			if err != nil {
				t.Fatalf("appendFrame() error = %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("appendFrame() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAppendFrameMismatch(t *testing.T) {
	start := []float32{0.25}
	tests := []struct {
		name     string
		f        *frame.Frame
		channels int
		bits     int
	}{
		{"fewer channels than the stream", testFrame(16, []int32{1, 2}), 2, 16},
		{"more channels than the stream", testFrame(16, []int32{1}, []int32{2}), 1, 16},
		{"other bit depth", testFrame(24, []int32{1, 2}), 1, 16},
		{"channels of different length", testFrame(16, []int32{1, 2}, []int32{3}), 2, 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := appendFrame(start, tt.f, tt.channels, tt.bits)
			if !errors.Is(err, ErrCorrupt) {
				t.Errorf("error = %v, want one wrapping ErrCorrupt", err)
			}
			if !slices.Equal(got, start) {
				t.Errorf("samples = %v, want them unchanged (%v)", got, start)
			}
		})
	}
}
