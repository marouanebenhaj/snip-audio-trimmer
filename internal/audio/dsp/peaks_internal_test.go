package dsp

import (
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

// The pyramid's layout: level k summarises blocks of BlockSize<<k frames,
// one MinMax per block and channel (interleaved like the samples), and
// the last level has a single block.
func TestLevels(t *testing.T) {
	const frames = 70_000 // 274 level-0 blocks, the last one partial
	b := testsignal.Noise(1, 9, 48000, 2, (frames+1)*time.Second/48000)
	b.Samples = b.Samples[:frames*2] // exactly 70 000 frames
	p := BuildPeaks(b)

	wantBlocks := []int{274, 137, 69, 35, 18, 9, 5, 3, 2, 1}
	if len(p.levels) != len(wantBlocks) {
		t.Fatalf("got %d levels, want %d", len(p.levels), len(wantBlocks))
	}
	for k, level := range p.levels {
		if len(level) != wantBlocks[k]*2 {
			t.Fatalf("level %d has %d entries, want %d blocks × 2 channels", k, len(level), wantBlocks[k])
		}
		size := BlockSize << k
		for blk := range wantBlocks[k] {
			start, end := blk*size, min((blk+1)*size, frames)
			for ch := range 2 {
				want := MinMax{Min: b.Samples[start*2+ch], Max: b.Samples[start*2+ch]}
				for f := start; f < end; f++ {
					want.Min = min(want.Min, b.Samples[f*2+ch])
					want.Max = max(want.Max, b.Samples[f*2+ch])
				}
				if got := level[blk*2+ch]; got != want {
					t.Fatalf("level %d, block %d, channel %d = %+v, want %+v", k, blk, ch, got, want)
				}
			}
		}
	}
}

func TestBuildPeaksSharesSamples(t *testing.T) {
	// The pyramid reads edge frames from the buffer itself: no copy of the
	// audio (a 1-hour file is 1.4 GB).
	b := testsignal.Silence(48000, 1, time.Second)
	p := BuildPeaks(b)
	if len(p.samples) == 0 || &p.samples[0] != &b.Samples[0] {
		t.Error("Peaks holds a copy of the samples, want the buffer's own slice")
	}
}
