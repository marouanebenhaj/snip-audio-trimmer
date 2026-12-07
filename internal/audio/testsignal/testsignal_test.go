package testsignal_test

import (
	"math"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

// tolerance is how close two float32 samples must be to count as equal.
// float32 has about 7 significant digits, so 1e-6 is tight but safe for [-1, 1].
const tolerance = 1e-6

func TestFrameCount(t *testing.T) {
	tests := []struct {
		name       string
		sampleRate int
		d          time.Duration
		want       int
	}{
		{"one second at 44.1 kHz", 44100, time.Second, 44100},
		{"half a second at 48 kHz", 48000, 500 * time.Millisecond, 24000},
		{"zero duration", 44100, 0, 0},
		{"partial frame is cut off", 44100, time.Millisecond, 44}, // 44.1 -> 44
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := testsignal.Silence(tt.sampleRate, 1, tt.d)
			if got := b.Frames(); got != tt.want {
				t.Errorf("Frames() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSilence(t *testing.T) {
	b := testsignal.Silence(44100, 2, time.Second)

	if err := b.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	if b.SampleRate != 44100 || b.Channels != 2 {
		t.Errorf("got %d Hz / %d ch, want 44100 Hz / 2 ch", b.SampleRate, b.Channels)
	}
	if got := b.Frames(); got != 44100 {
		t.Errorf("Frames() = %d, want 44100", got)
	}
	for i, s := range b.Samples {
		if s != 0 {
			t.Fatalf("Samples[%d] = %v, want 0", i, s)
		}
	}
}

// At freq = sampleRate/4 one cycle is exactly 4 samples, so a sine that
// starts at phase 0 must produce 0, +amp, 0, -amp, 0, +amp, ...
func TestSineKnownValues(t *testing.T) {
	const amp = 0.5
	b := testsignal.Sine(11025, amp, 44100, 1, 10*time.Millisecond)

	want := []float32{0, amp, 0, -amp}
	for i, s := range b.Samples {
		if math.Abs(float64(s-want[i%4])) > tolerance {
			t.Fatalf("Samples[%d] = %v, want %v", i, s, want[i%4])
		}
	}
}

func TestSineSameOnEveryChannel(t *testing.T) {
	const channels = 2
	b := testsignal.Sine(440, 0.8, 48000, channels, 100*time.Millisecond)

	if err := b.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	for f := range b.Frames() {
		left, right := b.Samples[f*channels], b.Samples[f*channels+1]
		if left != right {
			t.Fatalf("frame %d: left %v != right %v", f, left, right)
		}
	}
}

// A sine with amplitude A has peak A and RMS A/√2. This catches a wrong
// formula (e.g. degrees instead of radians) even when the length is right.
func TestSinePeakAndRMS(t *testing.T) {
	const amp = 0.8
	b := testsignal.Sine(1000, amp, 44100, 1, time.Second)

	var peak, sumSquares float64
	for _, s := range b.Samples {
		v := float64(s)
		peak = max(peak, math.Abs(v))
		sumSquares += v * v
	}
	rms := math.Sqrt(sumSquares / float64(len(b.Samples)))

	if math.Abs(peak-amp) > 1e-3 {
		t.Errorf("peak = %.4f, want %.4f", peak, amp)
	}
	if want := amp / math.Sqrt2; math.Abs(rms-want) > 1e-3 {
		t.Errorf("RMS = %.4f, want %.4f", rms, want)
	}
}

// Bad arguments are programmer mistakes in a test, so the helpers panic
// (like regexp.MustCompile) instead of returning an error.
func TestPanicsOnInvalidArgs(t *testing.T) {
	tests := []struct {
		name string
		fn   func()
	}{
		{"silence zero sample rate", func() { testsignal.Silence(0, 1, time.Second) }},
		{"silence zero channels", func() { testsignal.Silence(44100, 0, time.Second) }},
		{"silence too many channels", func() { testsignal.Silence(44100, 9, time.Second) }},
		{"silence negative duration", func() { testsignal.Silence(44100, 1, -time.Second) }},
		{"sine zero sample rate", func() { testsignal.Sine(440, 1, 0, 1, time.Second) }},
		{"sine zero channels", func() { testsignal.Sine(440, 1, 44100, 0, time.Second) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic, got none")
				}
			}()
			tt.fn()
		})
	}
}
