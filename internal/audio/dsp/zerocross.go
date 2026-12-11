package dsp

import "github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"

// NearestZeroCrossing returns the frame closest to frame, at most maxDist
// frames away, where the audio crosses zero. A crossing at f means the
// mix (the sum of all channels) changes sign between frame f-1 and frame
// f; zero counts as positive, so silence has no crossings. Cutting at a
// crossing avoids the click of a sudden jump.
//
// The search looks at frame, frame-1, frame+1, frame-2, … so the nearest
// crossing wins and, on a tie, the earlier one. With no crossing in reach
// it returns frame unchanged. It never panics: frame and maxDist may lie
// outside the buffer.
func NearestZeroCrossing(b *audio.Buffer, frame, maxDist int) int {
	frames := b.Frames()
	mix := func(f int) float32 {
		var sum float32
		for c := range b.Channels {
			sum += b.Samples[f*b.Channels+c]
		}
		return sum
	}
	isCrossing := func(f int) bool {
		if f < 1 || f >= frames {
			return false
		}
		return (mix(f-1) < 0) != (mix(f) < 0)
	}

	for d := 0; d <= maxDist; d++ {
		if isCrossing(frame - d) {
			return frame - d
		}
		if d > 0 && isCrossing(frame+d) {
			return frame + d
		}
		// Both directions have left the buffer: nothing more to find.
		if frame-d < 1 && frame+d >= frames {
			break
		}
	}
	return frame
}
