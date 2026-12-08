package decode

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/hajimehoshi/go-mp3"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
)

// maxFrameSearch is how far past the ID3 tag findFrame looks for audio.
const maxFrameSearch = 64 << 10 // 64 KiB

// DecodeMP3 decodes an MPEG Layer III stream (an MP3 file).
//
// The channel count comes from the first frame header (go-mp3 always
// outputs stereo). If the decoder fails partway, the audio decoded so far
// is returned and Info.Truncated is set. Errors from the stream wrap
// ErrCorrupt.
func DecodeMP3(r io.Reader) (b *audio.Buffer, info Info, err error) {
	// go-mp3 can panic on broken input; turn that into an error.
	defer func() {
		if p := recover(); p != nil {
			b = nil
			info = Info{}
			err = fmt.Errorf("%w: MP3 decoder crashed: %v", ErrCorrupt, p)
		}
	}()

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, Info{}, fmt.Errorf("reading MP3: %w", err)
	}
	pos, channels, ok := findFrame(data)
	if !ok {
		return nil, Info{}, fmt.Errorf("%w: no valid MP3 frame found", ErrCorrupt)
	}
	// Hide bytes.Reader's Seek so go-mp3 doesn't pre-scan the whole file.
	src := struct{ io.Reader }{bytes.NewReader(data[pos:])}
	d, err := mp3.NewDecoder(src)
	if err != nil {
		return nil, Info{}, fmt.Errorf("%w: creating MP3 decoder: %v", ErrCorrupt, err)
	}
	samples, truncated := readMP3(d, channels)
	if len(samples) == 0 {
		return nil, Info{}, fmt.Errorf("%w: no audio decoded", ErrCorrupt)
	}

	b = &audio.Buffer{Samples: samples, SampleRate: d.SampleRate(), Channels: channels}
	info = Info{
		Format:     "MP3",
		Codec:      "MPEG Layer III",
		SampleRate: d.SampleRate(),
		Channels:   channels,
		BitDepth:   0, // lossy: no bit depth
		Duration:   b.Duration(),
		Truncated:  truncated,
	}
	return b, info, nil
}

// readMP3 reads all PCM from d (16-bit stereo) and converts it to float32
// samples with the given channel count (1 keeps only the left channel).
// truncated reports whether the decoder failed before the end.
func readMP3(d io.Reader, channels int) (samples []float32, truncated bool) {
	block := make([]byte, 4096*4) // 4096 stereo frames × 4 bytes
	dec := sampleDecoder(1, 16)   // 16-bit little-endian PCM, from the WAV code

	for {
		got, err := io.ReadFull(d, block)
		whole := got / 4 * 4 // drop any partial frame

		for i := 0; i < whole; i += 4 {
			samples = append(samples, dec(block[i:i+2])) // left
			if channels == 2 {
				samples = append(samples, dec(block[i+2:i+4])) // right
			}
		}

		if err == nil {
			continue // block was full, keep going
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return samples, false // normal end
		}
		return samples, true // go-mp3 failed partway
	}
}

// parseFrameHeader checks the 4-byte MPEG audio frame header at the start
// of h. It accepts only valid Layer III headers and returns their channel
// count.
//
//	AAAAAAAA AAABBCCD EEEEFFGH IIJJKLMM
//	A sync (11 ones)  B version  C layer  E bitrate  F sample rate  I channel mode
func parseFrameHeader(h []byte) (channels int, ok bool) {
	if len(h) < 4 {
		return 0, false
	}

	header := binary.BigEndian.Uint32(h[:4])

	const syncMask uint32 = 0xFFE00000
	if header&syncMask != syncMask {
		return 0, false
	}

	version := (header >> 19) & 0x3
	layer := (header >> 17) & 0x3
	bitrateIdx := (header >> 12) & 0xF
	rateIdx := (header >> 10) & 0x3
	channelMode := (header >> 6) & 0x3

	switch {
	case version == 0b01: // reserved
		return 0, false
	case layer != 0b01: // 01 = Layer III
		return 0, false
	case bitrateIdx == 0 || bitrateIdx == 15: // "free" and "bad"
		return 0, false
	case rateIdx == 0b11: // reserved
		return 0, false
	}

	if channelMode == 0b11 { // mono
		return 1, true
	}
	return 2, true
}

// id3Size returns the total length of the ID3v2 tag at the start of data
// (header, body and optional footer), or 0 if data doesn't start with one.
func id3Size(data []byte) int {
	if len(data) < 10 || string(data[:3]) != "ID3" {
		return 0
	}
	// Syncsafe integer: 4 bytes of 7 bits each.
	size := int(data[6])<<21 | int(data[7])<<14 | int(data[8])<<7 | int(data[9])
	size += 10 // header
	if data[5]&0x10 != 0 {
		size += 10 // footer (ID3v2.4)
	}
	return size
}

// findFrame returns the offset and channel count of the first valid
// MPEG Layer III frame header after any ID3v2 tag. It searches at most
// maxFrameSearch bytes past the tag.
func findFrame(data []byte) (pos, channels int, ok bool) {
	start := id3Size(data)
	if start >= len(data) {
		return 0, 0, false
	}
	end := min(start+maxFrameSearch, len(data))
	for i := start; i < end; i++ {
		if ch, ok := parseFrameHeader(data[i:]); ok {
			return i, ch, true
		}
	}
	return 0, 0, false
}
