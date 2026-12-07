// Package testsignal generates audio in code for tests: silence, sine
// waves, sums of sines and seeded noise. Nothing here reads files.
package testsignal

import (
	"fmt"
	"math"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
)

// Silence returns d of digital silence.
// It panics if sampleRate, channels or d is invalid.
func Silence(sampleRate, channels int, d time.Duration) *audio.Buffer {
	return newBuffer(sampleRate, channels, d)
}

// Sine returns a sine wave of the given frequency (Hz) and amplitude,
// starting at phase 0, with the same signal on every channel.
// It panics if sampleRate, channels or d is invalid.
func Sine(freq, amp float64, sampleRate, channels int, d time.Duration) *audio.Buffer {
	b := newBuffer(sampleRate, channels, d)
	step := 2 * math.Pi * freq / float64(sampleRate) // phase advance per frame, in radians
	for f := range b.Frames() {
		v := float32(amp * math.Sin(step*float64(f)))
		frame := b.Samples[f*channels : (f+1)*channels]
		for c := range frame {
			frame[c] = v
		}
	}
	return b
}

// newBuffer returns a zeroed buffer of duration d.
// It panics if sampleRate, channels or d is invalid.
func newBuffer(sampleRate, channels int, d time.Duration) *audio.Buffer {
	if sampleRate <= 0 {
		panic(fmt.Sprintf("testsignal: invalid sample rate %d", sampleRate))
	}
	if channels <= 0 || channels > audio.MaxChannels {
		panic(fmt.Sprintf("testsignal: invalid number of channels %d", channels))
	}
	if d < 0 {
		panic(fmt.Sprintf("testsignal: invalid duration %v", d))
	}

	// Integer maths only: multiply before dividing so 1ms @ 44.1 kHz gives
	// 44 frames, not 0, and no float rounding can lose a frame.
	frames := int(int64(d) * int64(sampleRate) / int64(time.Second))

	return &audio.Buffer{
		Samples:    make([]float32, frames*channels),
		SampleRate: sampleRate,
		Channels:   channels,
	}
}
