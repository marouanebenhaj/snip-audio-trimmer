// Package dsp holds the signal processing that works on an audio.Buffer:
// waveform peaks now; STFT, fades and normalize later.
package dsp

import (
	"math"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
)

// BlockSize is the number of frames summarised by one level-0 entry.
const BlockSize = 256

// MinMax is the lowest and the highest sample in a range of frames.
type MinMax struct {
	Min, Max float32
}

// empty is the starting value for a min/max search: any real sample
// replaces both fields.
var empty = MinMax{Min: float32(math.Inf(1)), Max: float32(math.Inf(-1))}

// merge returns the MinMax covering both m and o.
func (m MinMax) merge(o MinMax) MinMax {
	return MinMax{Min: min(m.Min, o.Min), Max: max(m.Max, o.Max)}
}

// add returns m widened to include sample s.
func (m MinMax) add(s float32) MinMax {
	return MinMax{Min: min(m.Min, s), Max: max(m.Max, s)}
}

// Peaks is a min/max pyramid over a buffer's frames, per channel. Level k
// summarises blocks of BlockSize<<k frames. It is read-only once built, so
// it is safe for concurrent use.
//
// Memory: all levels together hold about 2 × frames/BlockSize entries per
// channel (each level is half the one below), about 22 MB for an hour of
// 48 kHz stereo.
type Peaks struct {
	samples  []float32 // the buffer's own samples (not a copy), for the edges of a range
	channels int
	frames   int
	levels   [][]MinMax // levels[k][block*channels+ch]
}

// BuildPeaks computes the pyramid for b in one pass over its samples.
// Level 0 is read from the samples; every higher level merges the blocks
// of the level below in pairs, until a single block covers the buffer.
func BuildPeaks(b *audio.Buffer) *Peaks {
	p := &Peaks{samples: b.Samples, channels: b.Channels, frames: b.Frames()}
	ch := p.channels

	n := (p.frames + BlockSize - 1) / BlockSize // ⌈frames / BlockSize⌉; the last block may be partial
	if n == 0 {
		return p
	}

	level := make([]MinMax, n*ch)
	for blk := range n {
		start := blk * BlockSize
		end := min(start+BlockSize, p.frames)
		for c := range ch {
			mm := empty
			for f := start; f < end; f++ {
				mm = mm.add(p.samples[f*ch+c])
			}
			level[blk*ch+c] = mm
		}
	}
	p.levels = append(p.levels, level)

	for n > 1 {
		prev := level
		n = (n + 1) / 2 // an odd block count leaves a last block without a partner
		level = make([]MinMax, n*ch)
		for blk := range n {
			for c := range ch {
				mm := prev[2*blk*ch+c]
				if right := (2*blk+1)*ch + c; right < len(prev) {
					mm = mm.merge(prev[right])
				}
				level[blk*ch+c] = mm
			}
		}
		p.levels = append(p.levels, level)
	}
	return p
}

// Frames returns the number of frames of the buffer the pyramid was built from.
func (p *Peaks) Frames() int { return p.frames }

// Channels returns the buffer's channel count.
func (p *Peaks) Channels() int { return p.channels }

// Range returns the min and max of channel ch over frames [start, end).
// start and end are clamped to the buffer; an empty range or a channel
// that doesn't exist gives the zero MinMax.
//
// The answer is exact (the same as looping over every frame). The range is
// covered by: the frames before the first multiple of BlockSize (read
// from the samples), then at each position the biggest stored block that
// starts there and fits before end, then the frames after the last whole
// block. That is at most 2 × (BlockSize-1) samples plus about two blocks
// per level, whatever the length of the range.
func (p *Peaks) Range(ch, start, end int) MinMax {
	start = max(start, 0)
	end = min(end, p.frames)
	if ch < 0 || ch >= p.channels || start >= end {
		return MinMax{}
	}

	mm := empty
	pos := start
	for pos < end && pos%BlockSize != 0 { // head
		mm = mm.add(p.samples[pos*p.channels+ch])
		pos++
	}
	for pos+BlockSize <= end { // whole blocks
		// pos is a multiple of BlockSize here, so level 0 always fits.
		// Climb while the next level's block also starts at pos and fits.
		k := 0
		for k+1 < len(p.levels) {
			size := BlockSize << (k + 1)
			if pos%size != 0 || pos+size > end {
				break
			}
			k++
		}
		mm = mm.merge(p.levels[k][pos/(BlockSize<<k)*p.channels+ch])
		pos += BlockSize << k
	}
	for pos < end { // tail
		mm = mm.add(p.samples[pos*p.channels+ch])
		pos++
	}
	return mm
}

// Columns splits frames [start, end) into n columns and returns the
// MinMax of every column, per channel: result[ch][column].
//
// Column i covers frames [start + i·span/n, start + (i+1)·span/n), with
// span = end - start, so the columns have no gaps or overlaps and the last
// one ends exactly at end. There are never more columns than frames. An
// empty range or n <= 0 gives an empty (not nil) slice per channel.
func (p *Peaks) Columns(start, end, n int) [][]MinMax {
	start = max(start, 0)
	end = min(end, p.frames)
	out := make([][]MinMax, p.channels)
	if start >= end || n <= 0 {
		for c := range out {
			out[c] = []MinMax{}
		}
		return out
	}

	span := end - start
	n = min(n, span)
	for c := range out {
		cols := make([]MinMax, n)
		for i := range n {
			cols[i] = p.Range(c, start+i*span/n, start+(i+1)*span/n)
		}
		out[c] = cols
	}
	return out
}
