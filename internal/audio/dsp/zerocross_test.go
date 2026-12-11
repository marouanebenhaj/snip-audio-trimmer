package dsp_test

import (
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/dsp"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

func mono(samples ...float32) *audio.Buffer {
	return &audio.Buffer{Samples: samples, SampleRate: 48000, Channels: 1}
}

func TestNearestZeroCrossingKnown(t *testing.T) {
	// frame:        0    1    2    3     4     5     6    7
	b := mono(0.5, 0.3, 0.1, -0.2, -0.4, -0.1, 0.2, 0.6)
	// Crossings at 3 (0.1 → -0.2) and 6 (-0.1 → 0.2).
	for _, tt := range []struct{ frame, maxDist, want int }{
		{3, 0, 3},  // on a crossing
		{2, 0, 2},  // maxDist 0: only the frame itself, not a crossing
		{2, 1, 3},  // one to the right
		{4, 1, 3},  // one to the left
		{0, 2, 0},  // nearest crossing is 3 away: out of reach
		{0, 3, 3},  //   … and in reach
		{5, 1, 6},  // 6 is 1 away, 3 is 2 away
		{8, 2, 6},  // frame == Frames() is allowed
		{8, 1, 8},  // nothing within 1 of the end
		{1, 99, 3}, // maxDist past the file
	} {
		if got := dsp.NearestZeroCrossing(b, tt.frame, tt.maxDist); got != tt.want {
			t.Errorf("NearestZeroCrossing(frame %d, maxDist %d) = %d, want %d", tt.frame, tt.maxDist, got, tt.want)
		}
	}
}

func TestNearestZeroCrossingTiePicksEarlier(t *testing.T) {
	// Crossings at 2 and 4; frame 3 is 1 away from both.
	b := mono(0.5, 0.5, -0.5, -0.5, 0.5, 0.5)
	if got := dsp.NearestZeroCrossing(b, 3, 5); got != 2 {
		t.Errorf("tie: got %d, want 2 (the earlier crossing)", got)
	}
}

func TestNearestZeroCrossingZeroIsPositive(t *testing.T) {
	b := mono(-0.5, 0, 0.5)
	if got := dsp.NearestZeroCrossing(b, 2, 0); got != 2 {
		t.Errorf("0 → 0.5 is not a crossing, but frame 2 snapped to %d", got)
	}
	if got := dsp.NearestZeroCrossing(b, 2, 1); got != 1 {
		t.Errorf("-0.5 → 0 is a crossing: got %d, want 1", got)
	}
}

func TestNearestZeroCrossingNoCrossings(t *testing.T) {
	dc := mono(0.3, 0.3, 0.3, 0.3, 0.3)
	silence := testsignal.Silence(48000, 2, 10*time.Millisecond)
	for name, b := range map[string]*audio.Buffer{"DC": dc, "silence": silence} {
		if got := dsp.NearestZeroCrossing(b, 2, 100); got != 2 {
			t.Errorf("%s: got %d, want the frame unchanged (2)", name, got)
		}
	}
}

func TestNearestZeroCrossingUsesChannelSum(t *testing.T) {
	// Stereo, L R per frame.
	// Frames 0→1: L crosses (0.2 → -0.1) but L+R stays positive (0.7 → 0.4).
	// Frames 1→2: neither channel crosses alone… L+R does: 0.4 → -0.2.
	b := &audio.Buffer{
		Samples:    []float32{0.2, 0.5, -0.1, 0.5, 0.3, -0.5},
		SampleRate: 48000,
		Channels:   2,
	}
	if got := dsp.NearestZeroCrossing(b, 1, 0); got != 1 {
		t.Errorf("only L crosses at 1, the sum doesn't: got %d, want 1 (unchanged)", got)
	}
	if got := dsp.NearestZeroCrossing(b, 1, 1); got != 2 {
		t.Errorf("the sum crosses at 2: got %d, want 2", got)
	}
}

func TestNearestZeroCrossingSine(t *testing.T) {
	// 100 Hz at 48 kHz crosses zero every 240 frames.
	b := testsignal.Sine(100, 0.5, 48000, 1, 100*time.Millisecond)
	for _, frame := range []int{130, 230, 250, 1000, 3333} {
		got := dsp.NearestZeroCrossing(b, frame, 240)
		nearest := (frame + 120) / 240 * 240
		if d := got - nearest; d < -1 || d > 1 {
			t.Errorf("frame %d snapped to %d, want within 1 of %d", frame, got, nearest)
		}
		if (b.Samples[got-1] < 0) == (b.Samples[got] < 0) {
			t.Errorf("frame %d snapped to %d, but %g → %g is not a crossing", frame, got, b.Samples[got-1], b.Samples[got])
		}
	}
}

func TestNearestZeroCrossingEdges(t *testing.T) {
	b := mono(0.5, -0.5, 0.5)
	for _, tt := range []struct{ frame, maxDist, want int }{
		{0, 0, 0},   // frame 0 can't be a crossing
		{0, 1, 1},   //
		{3, 0, 3},   // frame == Frames()
		{3, 1, 2},   //
		{-5, 1, -5}, // out of range: unchanged, no panic
		{9, 1, 9},   //
		{0, 1 << 30, 1},
	} {
		if got := dsp.NearestZeroCrossing(b, tt.frame, tt.maxDist); got != tt.want {
			t.Errorf("NearestZeroCrossing(frame %d, maxDist %d) = %d, want %d", tt.frame, tt.maxDist, got, tt.want)
		}
	}
	empty := &audio.Buffer{SampleRate: 48000, Channels: 2}
	if got := dsp.NearestZeroCrossing(empty, 0, 100); got != 0 {
		t.Errorf("empty buffer: got %d, want 0", got)
	}
}
