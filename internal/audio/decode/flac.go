package decode

import (
	"errors"
	"fmt"
	"io"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
)

// DecodeFLAC decodes a FLAC stream.
//
// If the stream is damaged or ends early, the frames decoded so far are
// returned and Info.Truncated is set. Errors wrap ErrCorrupt.
func DecodeFLAC(r io.Reader) (b *audio.Buffer, info Info, err error) {
	// A panic in the library becomes ErrCorrupt (same as MP3).
	defer func() {
		if p := recover(); p != nil {
			b, info = nil, Info{}
			err = fmt.Errorf("%w: FLAC decoder crashed: %v", ErrCorrupt, p)
		}
	}()

	stream, err := flac.New(r)
	if err != nil {
		return nil, Info{}, fmt.Errorf("%w: reading FLAC header: %v", ErrCorrupt, err)
	}

	si := stream.Info
	channels := int(si.NChannels)
	bits := int(si.BitsPerSample)
	rate := int(si.SampleRate)

	var samples []float32
	truncated := false
	for {
		f, err := stream.ParseNext()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			truncated = true
			break
		}
		samples, err = appendFrame(samples, f, channels, bits)
		if err != nil {
			truncated = true
			break
		}
	}
	if len(samples) == 0 {
		return nil, Info{}, fmt.Errorf("%w: no frames to decode", ErrCorrupt)
	}

	b = &audio.Buffer{Samples: samples, SampleRate: rate, Channels: channels}
	// STREAMINFO promises more frames than we got: the file ends early.
	if si.NSamples != 0 && uint64(b.Frames()) < si.NSamples {
		truncated = true
	}
	info = Info{
		Format:     "FLAC",
		Codec:      "Lossless",
		SampleRate: rate,
		Channels:   channels,
		BitDepth:   bits,
		Duration:   b.Duration(),
		Truncated:  truncated,
	}
	return b, info, nil
}

// appendFrame converts one decoded FLAC frame to float32, interleaves its
// channels and appends the result to samples. If the frame doesn't match
// the stream (channel count, bit depth, channel lengths), it returns
// samples unchanged and an error wrapping ErrCorrupt.
func appendFrame(samples []float32, f *frame.Frame, channels, bits int) ([]float32, error) {
	// 1. Checks — all BEFORE any append.
	if len(f.Subframes) != channels {
		return samples, fmt.Errorf("%w: frame has %d channels, stream has %d",
			ErrCorrupt, len(f.Subframes), channels)
	}
	if int(f.BitsPerSample) != bits {
		return samples, fmt.Errorf("%w: frame has %d bits per sample, stream has %d",
			ErrCorrupt, f.BitsPerSample, bits)
	}
	n := len(f.Subframes[0].Samples)
	for _, sf := range f.Subframes {
		if len(sf.Samples) != n {
			return samples, fmt.Errorf("%w: channels of a frame differ in length", ErrCorrupt)
		}
	}
	scale := float32(int64(1) << (bits - 1))

	for i := range n {
		for _, sf := range f.Subframes {
			samples = append(samples, float32(sf.Samples[i])/scale)
		}
	}
	return samples, nil
}
