package audio

import (
	"errors"
	"testing"
	"time"
)

// newCounting returns a buffer whose samples are 0, 1, 2, ... so tests can
// tell exactly which samples a slice points at.
func newCounting(frames, channels, sampleRate int) *Buffer {
	s := make([]float32, frames*channels)
	for i := range s {
		s[i] = float32(i)
	}
	return &Buffer{Samples: s, SampleRate: sampleRate, Channels: channels}
}

func TestFrames(t *testing.T) {
	tests := []struct {
		name     string
		samples  int
		channels int
		want     int
	}{
		{"empty mono", 0, 1, 0},
		{"mono", 10, 1, 10},
		{"stereo", 10, 2, 5},
		{"zero channels does not panic", 10, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Buffer{Samples: make([]float32, tt.samples), SampleRate: 44100, Channels: tt.channels}
			if got := b.Frames(); got != tt.want {
				t.Errorf("Frames() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDuration(t *testing.T) {
	tests := []struct {
		name       string
		frames     int
		channels   int
		sampleRate int
		want       time.Duration
	}{
		{"one second mono", 44100, 1, 44100, time.Second},
		{"half second stereo", 22050, 2, 44100, 500 * time.Millisecond},
		{"one frame truncates to whole ns", 1, 1, 48000, 20833 * time.Nanosecond},
		{"empty", 0, 2, 48000, 0},
		{"zero sample rate does not panic", 10, 1, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := newCounting(tt.frames, tt.channels, tt.sampleRate)
			if got := b.Duration(); got != tt.want {
				t.Errorf("Duration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		buf     Buffer
		wantErr bool
	}{
		{"valid stereo", Buffer{Samples: make([]float32, 8), SampleRate: 48000, Channels: 2}, false},
		{"valid empty", Buffer{SampleRate: 44100, Channels: 1}, false},
		{"valid max channels", Buffer{Samples: make([]float32, MaxChannels), SampleRate: 44100, Channels: MaxChannels}, false},
		{"zero sample rate", Buffer{Samples: make([]float32, 2), SampleRate: 0, Channels: 1}, true},
		{"negative sample rate", Buffer{Samples: make([]float32, 2), SampleRate: -1, Channels: 1}, true},
		{"zero channels", Buffer{Samples: make([]float32, 2), SampleRate: 44100, Channels: 0}, true},
		{"too many channels", Buffer{SampleRate: 44100, Channels: MaxChannels + 1}, true},
		{"partial frame", Buffer{Samples: make([]float32, 5), SampleRate: 44100, Channels: 2}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.buf.Validate()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidBuffer) {
					t.Errorf("Validate() = %v, want an error wrapping ErrInvalidBuffer", err)
				}
				return
			}
			if err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestSlice(t *testing.T) {
	// 10 stereo frames: frame f holds samples 2f and 2f+1.
	b := newCounting(10, 2, 48000)

	tests := []struct {
		name       string
		start, end int
		wantFrames int
		wantFirst  float32 // first sample of the result, checked only if wantFrames > 0
	}{
		{"whole buffer", 0, 10, 10, 0},
		{"middle", 3, 7, 4, 6},
		{"last frame", 9, 10, 1, 18},
		{"empty range is allowed", 5, 5, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := b.Slice(tt.start, tt.end)
			if err != nil {
				t.Fatalf("Slice(%d, %d) error: %v", tt.start, tt.end, err)
			}
			if got.Frames() != tt.wantFrames {
				t.Errorf("Frames() = %d, want %d", got.Frames(), tt.wantFrames)
			}
			if got.SampleRate != b.SampleRate || got.Channels != b.Channels {
				t.Errorf("format = %d Hz/%d ch, want %d Hz/%d ch",
					got.SampleRate, got.Channels, b.SampleRate, b.Channels)
			}
			if tt.wantFrames > 0 && got.Samples[0] != tt.wantFirst {
				t.Errorf("first sample = %v, want %v", got.Samples[0], tt.wantFirst)
			}
		})
	}
}

func TestSliceOutOfRange(t *testing.T) {
	b := newCounting(10, 2, 48000)
	tests := []struct {
		name       string
		start, end int
	}{
		{"negative start", -1, 5},
		{"end past last frame", 0, 11},
		{"start after end", 6, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := b.Slice(tt.start, tt.end)
			if !errors.Is(err, ErrOutOfRange) {
				t.Errorf("Slice(%d, %d) error = %v, want ErrOutOfRange", tt.start, tt.end, err)
			}
			if got != nil {
				t.Errorf("Slice(%d, %d) returned a buffer on error", tt.start, tt.end)
			}
		})
	}
}

// Slice must not copy: trimming a 1-hour file should be instant.
func TestSliceSharesMemory(t *testing.T) {
	b := newCounting(10, 1, 48000)
	s, err := b.Slice(2, 4)
	if err != nil {
		t.Fatal(err)
	}
	s.Samples[0] = -1
	if b.Samples[2] != -1 {
		t.Errorf("writing to the slice did not change the original; Slice must share memory")
	}
}

// Appending to a slice must not overwrite samples of the original that lie
// after the slice (use a full slice expression: s[lo:hi:hi]).
func TestSliceAppendDoesNotClobberOriginal(t *testing.T) {
	b := newCounting(10, 1, 48000)
	s, err := b.Slice(2, 4)
	if err != nil {
		t.Fatal(err)
	}
	s.Samples = append(s.Samples, -1)
	if b.Samples[4] != 4 {
		t.Errorf("original sample 4 = %v after append to slice, want 4", b.Samples[4])
	}
}
