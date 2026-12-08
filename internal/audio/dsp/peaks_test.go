package dsp_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/dsp"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

// naive is the slow, obviously correct answer the pyramid must match:
// a loop over every frame of [start, end) in one channel.
func naive(b *audio.Buffer, ch, start, end int) dsp.MinMax {
	mm := dsp.MinMax{Min: b.Samples[start*b.Channels+ch], Max: b.Samples[start*b.Channels+ch]}
	for f := start + 1; f < end; f++ {
		s := b.Samples[f*b.Channels+ch]
		mm.Min = min(mm.Min, s)
		mm.Max = max(mm.Max, s)
	}
	return mm
}

// noise returns exactly frames frames of seeded white noise in [-1, 1).
// (testsignal works in durations, which don't always land on a whole
// number of frames.)
func noise(seed uint64, channels, frames int) *audio.Buffer {
	d := time.Duration(frames+1) * time.Second / 48000
	b := testsignal.Noise(1, seed, 48000, channels, d)
	b.Samples = b.Samples[:frames*channels]
	return b
}

// ramp is a mono buffer whose sample f is f/1000, so the min and max of a
// range are its first and last frame.
func ramp(frames int) *audio.Buffer {
	b := &audio.Buffer{Samples: make([]float32, frames), SampleRate: 48000, Channels: 1}
	for f := range frames {
		b.Samples[f] = float32(f) / 1000
	}
	return b
}

func TestRangeKnownValues(t *testing.T) {
	p := dsp.BuildPeaks(ramp(5000))
	tests := []struct {
		name       string
		start, end int
	}{
		{"one frame", 7, 8},
		{"inside one block", 10, 200},
		{"one whole block", 256, 512},
		{"across a block edge", 250, 260},
		{"many blocks, unaligned ends", 3, 4999},
		{"whole buffer", 0, 5000},
		{"last, partial block", 4864, 5000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := dsp.MinMax{Min: float32(tt.start) / 1000, Max: float32(tt.end-1) / 1000}
			if got := p.Range(0, tt.start, tt.end); got != want {
				t.Errorf("Range(0, %d, %d) = %+v, want %+v", tt.start, tt.end, got, want)
			}
		})
	}
}

func TestRangeStereoKeepsChannelsApart(t *testing.T) {
	// Left is a positive ramp, right the same ramp negated.
	b := &audio.Buffer{Samples: make([]float32, 2*1000), SampleRate: 48000, Channels: 2}
	for f := range 1000 {
		b.Samples[2*f] = float32(f) / 1000
		b.Samples[2*f+1] = -float32(f) / 1000
	}
	p := dsp.BuildPeaks(b)
	if p.Channels() != 2 || p.Frames() != 1000 {
		t.Fatalf("Channels, Frames = %d, %d; want 2, 1000", p.Channels(), p.Frames())
	}
	if got, want := p.Range(0, 0, 1000), (dsp.MinMax{Min: 0, Max: 0.999}); got != want {
		t.Errorf("left = %+v, want %+v", got, want)
	}
	if got, want := p.Range(1, 0, 1000), (dsp.MinMax{Min: -0.999, Max: 0}); got != want {
		t.Errorf("right = %+v, want %+v", got, want)
	}
}

// The core test: on random audio, thousands of random ranges, the pyramid
// gives exactly the naive answer.
func TestRangeMatchesNaive(t *testing.T) {
	sizes := []int{1, 255, 256, 257, 1000, 100_003} // around block edges, and not a power of two
	rng := rand.New(rand.NewPCG(1, 2))
	for _, frames := range sizes {
		for _, channels := range []int{1, 2} {
			b := noise(uint64(frames), channels, frames)
			p := dsp.BuildPeaks(b)
			for range 2000 {
				start := rng.IntN(frames)
				end := start + 1 + rng.IntN(frames-start)
				ch := rng.IntN(channels)
				if got, want := p.Range(ch, start, end), naive(b, ch, start, end); got != want {
					t.Fatalf("%d frames, %d ch: Range(%d, %d, %d) = %+v, want %+v",
						frames, channels, ch, start, end, got, want)
				}
			}
		}
	}
}

func TestRangeOutOfBounds(t *testing.T) {
	p := dsp.BuildPeaks(ramp(1000))
	if got, want := p.Range(0, -50, 10), p.Range(0, 0, 10); got != want {
		t.Errorf("start < 0: got %+v, want it clamped to 0 (%+v)", got, want)
	}
	if got, want := p.Range(0, 990, 5000), p.Range(0, 990, 1000); got != want {
		t.Errorf("end > frames: got %+v, want it clamped to 1000 (%+v)", got, want)
	}
	for _, tt := range []struct{ ch, start, end int }{
		{0, 10, 10},     // empty
		{0, 20, 10},     // reversed
		{1, 0, 10},      // no such channel
		{-1, 0, 10},     // no such channel
		{0, 2000, 3000}, // entirely after the end
	} {
		if got := p.Range(tt.ch, tt.start, tt.end); got != (dsp.MinMax{}) {
			t.Errorf("Range(%d, %d, %d) = %+v, want the zero MinMax", tt.ch, tt.start, tt.end, got)
		}
	}
}

func TestEmptyBuffer(t *testing.T) {
	p := dsp.BuildPeaks(&audio.Buffer{SampleRate: 48000, Channels: 2})
	if p.Frames() != 0 || p.Channels() != 2 {
		t.Errorf("Frames, Channels = %d, %d; want 0, 2", p.Frames(), p.Channels())
	}
	if got := p.Range(0, 0, 10); got != (dsp.MinMax{}) {
		t.Errorf("Range on an empty buffer = %+v, want the zero MinMax", got)
	}
	cols := p.Columns(0, 10, 5)
	if len(cols) != 2 || len(cols[0]) != 0 || len(cols[1]) != 0 {
		t.Errorf("Columns on an empty buffer = %v, want 2 empty channels", cols)
	}
}

func TestColumns(t *testing.T) {
	b := noise(7, 2, 12_000)
	p := dsp.BuildPeaks(b)
	start, end, n := 1234, 11_111, 300

	cols := p.Columns(start, end, n)
	if len(cols) != 2 {
		t.Fatalf("got %d channels, want 2", len(cols))
	}
	for ch := range cols {
		if len(cols[ch]) != n {
			t.Fatalf("channel %d: %d columns, want %d", ch, len(cols[ch]), n)
		}
		// Column i covers frames [start + i·span/n, start + (i+1)·span/n):
		// no gaps, no overlaps, and together exactly [start, end).
		span := end - start
		for i, got := range cols[ch] {
			a, z := start+i*span/n, start+(i+1)*span/n
			if want := naive(b, ch, a, z); got != want {
				t.Fatalf("channel %d, column %d (frames %d–%d) = %+v, want %+v", ch, i, a, z, got, want)
			}
		}
	}
}

func TestColumnsWholeFileInOne(t *testing.T) {
	b := noise(3, 1, 4800)
	p := dsp.BuildPeaks(b)
	cols := p.Columns(0, b.Frames(), 1)
	if want := naive(b, 0, 0, b.Frames()); len(cols[0]) != 1 || cols[0][0] != want {
		t.Errorf("Columns(0, all, 1) = %+v, want [%+v]", cols[0], want)
	}
}

func TestColumnsNeverWiderThanFrames(t *testing.T) {
	// 10 frames can't fill 100 columns: we get one column per frame.
	p := dsp.BuildPeaks(ramp(1000))
	cols := p.Columns(500, 510, 100)
	if len(cols[0]) != 10 {
		t.Fatalf("got %d columns, want 10", len(cols[0]))
	}
	for i, mm := range cols[0] {
		v := float32(500+i) / 1000
		if mm != (dsp.MinMax{Min: v, Max: v}) {
			t.Errorf("column %d = %+v, want min = max = %v", i, mm, v)
		}
	}
}

func TestColumnsBadArguments(t *testing.T) {
	p := dsp.BuildPeaks(ramp(1000))
	for _, tt := range []struct{ start, end, n int }{
		{0, 1000, 0},
		{0, 1000, -3},
		{500, 500, 10},
		{600, 500, 10},
	} {
		cols := p.Columns(tt.start, tt.end, tt.n)
		if len(cols) != 1 || len(cols[0]) != 0 {
			t.Errorf("Columns(%d, %d, %d) = %v, want one empty channel", tt.start, tt.end, tt.n, cols)
		}
	}
}

// Benchmarks: run with
//
//	go test ./internal/audio/dsp/ -run '^$' -bench . -benchmem
//
// The interesting comparison is Columns (pyramid) vs ColumnsNaive on the
// same zoomed-out view.

const benchFrames = 10 * 60 * 48000 // 10 minutes at 48 kHz

func benchBuffer(b *testing.B) *audio.Buffer {
	b.Helper()
	return noise(1, 2, benchFrames)
}

func BenchmarkBuildPeaks(b *testing.B) {
	buf := benchBuffer(b)
	for b.Loop() {
		dsp.BuildPeaks(buf)
	}
}

func BenchmarkColumns(b *testing.B) {
	p := dsp.BuildPeaks(benchBuffer(b))
	for b.Loop() {
		p.Columns(0, benchFrames, 2000)
	}
}

func BenchmarkColumnsNaive(b *testing.B) {
	buf := benchBuffer(b)
	const n = 2000
	for b.Loop() {
		for ch := range buf.Channels {
			for i := range n {
				naive(buf, ch, i*benchFrames/n, (i+1)*benchFrames/n)
			}
		}
	}
}
