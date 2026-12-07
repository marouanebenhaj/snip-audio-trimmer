package testsignal_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

// MultiTone must equal the sample-by-sample sum of the separate sines.
func TestMultiToneIsSumOfSines(t *testing.T) {
	for _, channels := range []int{1, 2} {
		const rate, d = 44100, 50 * time.Millisecond
		got := testsignal.MultiTone([]testsignal.Tone{
			{Freq: 440, Amp: 0.3},
			{Freq: 1000, Amp: 0.2},
		}, rate, channels, d)
		a := testsignal.Sine(440, 0.3, rate, channels, d)
		b := testsignal.Sine(1000, 0.2, rate, channels, d)

		if err := got.Validate(); err != nil {
			t.Fatalf("%d ch: Validate() = %v, want nil", channels, err)
		}
		if len(got.Samples) != len(a.Samples) {
			t.Fatalf("%d ch: len = %d, want %d", channels, len(got.Samples), len(a.Samples))
		}
		for i := range got.Samples {
			want := a.Samples[i] + b.Samples[i]
			if math.Abs(float64(got.Samples[i]-want)) > tolerance {
				t.Fatalf("%d ch: Samples[%d] = %v, want %v", channels, i, got.Samples[i], want)
			}
		}
	}
}

func TestMultiToneNoTonesIsSilence(t *testing.T) {
	b := testsignal.MultiTone(nil, 44100, 2, 100*time.Millisecond)

	if got := b.Frames(); got != 4410 {
		t.Errorf("Frames() = %d, want 4410", got)
	}
	for i, s := range b.Samples {
		if s != 0 {
			t.Fatalf("Samples[%d] = %v, want 0", i, s)
		}
	}
}

// The same seed must give the same noise, so a failing test can be re-run
// and fail in exactly the same way. A different seed must give other noise.
func TestNoiseDeterministic(t *testing.T) {
	a := testsignal.Noise(0.5, 42, 44100, 2, 100*time.Millisecond)
	b := testsignal.Noise(0.5, 42, 44100, 2, 100*time.Millisecond)
	c := testsignal.Noise(0.5, 7, 44100, 2, 100*time.Millisecond)

	if !slices.Equal(a.Samples, b.Samples) {
		t.Error("same seed gave different noise")
	}
	if slices.Equal(a.Samples, c.Samples) {
		t.Error("different seeds gave identical noise")
	}
}

// Uniform noise in [-A, A] has mean 0 and RMS A/√3.
func TestNoiseRangeMeanAndRMS(t *testing.T) {
	const amp = 0.5
	b := testsignal.Noise(amp, 1, 44100, 1, time.Second)

	if err := b.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	var sum, sumSquares float64
	for i, s := range b.Samples {
		v := float64(s)
		if math.Abs(v) > amp {
			t.Fatalf("Samples[%d] = %v, outside [-%v, %v]", i, v, amp, amp)
		}
		sum += v
		sumSquares += v * v
	}
	n := float64(len(b.Samples))
	mean := sum / n
	rms := math.Sqrt(sumSquares / n)

	if math.Abs(mean) > 0.01 {
		t.Errorf("mean = %.4f, want about 0", mean)
	}
	if want := amp / math.Sqrt(3); math.Abs(rms-want) > 0.01 {
		t.Errorf("RMS = %.4f, want %.4f", rms, want)
	}
}

// Every sample gets its own random value: stereo noise must not be the
// same signal copied to both channels.
func TestNoiseChannelsDiffer(t *testing.T) {
	const channels = 2
	b := testsignal.Noise(0.5, 3, 44100, channels, 100*time.Millisecond)

	same := 0
	for f := range b.Frames() {
		if b.Samples[f*channels] == b.Samples[f*channels+1] {
			same++
		}
	}
	if same > b.Frames()/100 {
		t.Errorf("%d of %d frames have left == right, want almost none", same, b.Frames())
	}
}

func TestStep6PanicsOnInvalidArgs(t *testing.T) {
	tones := []testsignal.Tone{{Freq: 440, Amp: 0.5}}
	tests := []struct {
		name string
		fn   func()
	}{
		{"multitone zero sample rate", func() { testsignal.MultiTone(tones, 0, 1, time.Second) }},
		{"multitone negative duration", func() { testsignal.MultiTone(tones, 44100, 1, -time.Second) }},
		{"noise too many channels", func() { testsignal.Noise(0.5, 1, 44100, 9, time.Second) }},
		{"noise negative duration", func() { testsignal.Noise(0.5, 1, 44100, 1, -time.Second) }},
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
