package decode

// This file is a white-box test: it is in package decode (not decode_test),
// so it can call the private sampleDecoder directly.

import (
	"math"
	"testing"
)

func TestSampleDecoder(t *testing.T) {
	tests := []struct {
		name string
		code int
		bits int
		in   []byte
		want float32
	}{
		{"8-bit silence", 1, 8, []byte{128}, 0},
		{"8-bit min", 1, 8, []byte{0}, -1},
		{"8-bit max", 1, 8, []byte{255}, 127.0 / 128},

		{"16-bit half", 1, 16, []byte{0x00, 0x40}, 0.5},
		{"16-bit min", 1, 16, []byte{0x00, 0x80}, -1},
		{"16-bit -1 step", 1, 16, []byte{0xFF, 0xFF}, -1.0 / 32768},

		{"24-bit half", 1, 24, []byte{0x00, 0x00, 0x40}, 0.5},
		{"24-bit min (sign extension)", 1, 24, []byte{0x00, 0x00, 0x80}, -1},
		{"24-bit -1 step (sign extension)", 1, 24, []byte{0xFF, 0xFF, 0xFF}, -1.0 / 8388608},

		{"32-bit half", 1, 32, []byte{0x00, 0x00, 0x00, 0x40}, 0.5},
		{"32-bit min", 1, 32, []byte{0x00, 0x00, 0x00, 0x80}, -1},

		{"float32 -0.25", 3, 32, []byte{0x00, 0x00, 0x80, 0xBE}, -0.25},
		{"float64 0.75", 3, 64, []byte{0, 0, 0, 0, 0, 0, 0xE8, 0x3F}, 0.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dec := sampleDecoder(tt.code, tt.bits)
			if dec == nil {
				t.Fatalf("sampleDecoder(%d, %d) = nil, want a decoder", tt.code, tt.bits)
			}
			if got := dec(tt.in); math.Abs(float64(got-tt.want)) > 1e-9 {
				t.Errorf("decoder(% X) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSampleDecoderUnsupported(t *testing.T) {
	tests := []struct {
		name       string
		code, bits int
	}{
		{"ADPCM", 2, 4},
		{"12-bit PCM", 1, 12},
		{"16-bit float", 3, 16},
		{"unresolved extensible", 0xFFFE, 16},
	}
	for _, tt := range tests {
		if sampleDecoder(tt.code, tt.bits) != nil {
			t.Errorf("%s: sampleDecoder(%d, %d) != nil, want nil", tt.name, tt.code, tt.bits)
		}
	}
}
