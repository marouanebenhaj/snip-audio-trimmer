package decode

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
)

// DecodeWAV reads a complete WAV file from r.
//
// It supports integer PCM (8, 16, 24, 32 bit), IEEE float (32, 64 bit) and
// WAVE_FORMAT_EXTENSIBLE wrapping either. If the data chunk ends early, the
// whole frames that were read are returned and Info.Truncated is set.
// Errors wrap ErrUnsupported or ErrCorrupt.
func DecodeWAV(r io.Reader) (*audio.Buffer, Info, error) {
	hdr := make([]byte, 12)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, Info{}, fmt.Errorf("%w: reading RIFF header: %v", ErrCorrupt, err)
	}
	if !bytes.Equal(hdr[0:4], []byte("RIFF")) {
		return nil, Info{}, fmt.Errorf("%w: not a RIFF file (starts with %q)", ErrUnsupported, hdr[0:4])
	}
	if !bytes.Equal(hdr[8:12], []byte("WAVE")) {
		return nil, Info{}, fmt.Errorf("%w: RIFF file but not WAVE (%q)", ErrUnsupported, hdr[8:12])
	}
	var format *wavFormat // nil = no fmt chunk seen yet
	chunkHdr := make([]byte, 8)
	for {
		if _, err := io.ReadFull(r, chunkHdr); err != nil {
			return nil, Info{}, fmt.Errorf("%w: no data chunk (%v)", ErrCorrupt, err)
		}
		id := string(chunkHdr[0:4])
		size := int64(binary.LittleEndian.Uint32(chunkHdr[4:8]))
		switch id {
		case "fmt ":
			if size < 16 || size > 1024 {
				return nil, Info{}, fmt.Errorf("%w: fmt chunk size %d, want 16 to 1024", ErrCorrupt, size)
			}
			b := make([]byte, size)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, Info{}, fmt.Errorf("%w: reading fmt chunk (%v)", ErrCorrupt, err)
			}
			if size%2 == 1 {
				if _, err := io.CopyN(io.Discard, r, 1); err != nil {
					return nil, Info{}, fmt.Errorf("%w: fmt padding: %v", ErrCorrupt, err)
				}
			}
			f, err := parseFmt(b)
			if err != nil {
				return nil, Info{}, err
			}
			format = &f
		case "data":
			if format == nil {
				return nil, Info{}, fmt.Errorf("%w: data chunk before fmt chunk", ErrCorrupt)
			}
			return readData(r, *format, size)
		default:
			if _, err := io.CopyN(io.Discard, r, size+size%2); err != nil {
				return nil, Info{}, fmt.Errorf("%w: skipping unknown chunk %q (%v)", ErrCorrupt, id, err)
			}
		}
	}
}

// wavFormat holds the fields of a fmt chunk that decoding needs.
type wavFormat struct {
	code       int // 1 = PCM, 3 = IEEE float (extensible already resolved)
	channels   int
	sampleRate int
	blockAlign int // bytes per frame
	bits       int // bits per sample
}

// parseFmt decodes and validates the body of a fmt chunk.
// Errors wrap ErrCorrupt or ErrUnsupported.
func parseFmt(b []byte) (wavFormat, error) {
	if len(b) < 16 {
		return wavFormat{}, fmt.Errorf("%w: fmt chunk too short (%d bytes)", ErrCorrupt, len(b))
	}
	le := binary.LittleEndian
	f := wavFormat{
		code:       int(le.Uint16(b[0:2])),
		channels:   int(le.Uint16(b[2:4])),
		sampleRate: int(le.Uint32(b[4:8])),
		blockAlign: int(le.Uint16(b[12:14])),
		bits:       int(le.Uint16(b[14:16])),
	}
	if f.code == 0xFFFE {
		if len(b) < 40 {
			return wavFormat{}, fmt.Errorf("%w: extensible fmt chunk has %d bytes, want 40", ErrCorrupt, len(b))
		}
		f.code = int(le.Uint16(b[24:26]))
	}
	if f.channels < 1 {
		return wavFormat{}, fmt.Errorf("%w: %d channels", ErrCorrupt, f.channels)
	}
	if f.channels > audio.MaxChannels {
		return wavFormat{}, fmt.Errorf("%w: %d channels, Snip supports up to %d", ErrUnsupported, f.channels, audio.MaxChannels)
	}
	if f.sampleRate <= 0 {
		return wavFormat{}, fmt.Errorf("%w: sample rate %d", ErrCorrupt, f.sampleRate)
	}

	if sampleDecoder(f.code, f.bits) == nil {
		return wavFormat{}, fmt.Errorf("%w: format code %d with %d bits", ErrUnsupported, f.code, f.bits)
	}

	if f.blockAlign != f.channels*f.bits/8 {
		return wavFormat{}, fmt.Errorf("%w: block align %d, want %d", ErrCorrupt, f.blockAlign, f.channels*f.bits/8)
	}
	return f, nil
}

// readData reads up to size bytes of sample data from r and returns the
// decoded audio. If r ends early, the whole frames read so far are
// returned and Info.Truncated is set.
func readData(r io.Reader, f wavFormat, size int64) (*audio.Buffer, Info, error) {
	dec := sampleDecoder(f.code, f.bits)
	bytesPerSample := f.bits / 8
	block := make([]byte, 4096*f.blockAlign)
	var samples []float32
	truncated := false
	remaining := size

	for remaining > 0 {
		n := min(int64(len(block)), remaining)
		got, err := io.ReadFull(r, block[:n])

		whole := got / f.blockAlign * f.blockAlign
		for i := 0; i < whole; i += bytesPerSample {
			samples = append(samples, dec(block[i:i+bytesPerSample]))
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			truncated = true
			break
		}
		if err != nil {
			return nil, Info{}, fmt.Errorf("reading WAV data: %w", err)
		}
		remaining -= int64(got)
	}
	if len(samples) == 0 {
		return nil, Info{}, fmt.Errorf("%w: no audio frames in data chunk", ErrCorrupt)
	}

	b := &audio.Buffer{Samples: samples, SampleRate: f.sampleRate, Channels: f.channels}
	codec := "PCM"
	if f.code == 3 {
		codec = "IEEE float"
	}
	info := Info{
		Format:     "WAV",
		Codec:      codec,
		SampleRate: f.sampleRate,
		Channels:   f.channels,
		BitDepth:   f.bits,
		Duration:   b.Duration(),
		Truncated:  truncated,
	}
	return b, info, nil
}

// sampleDecoder returns a function that converts the bytes of one sample
// to a float32 in [-1, 1], or nil if code/bits is not supported.
func sampleDecoder(code, bits int) func([]byte) float32 {
	switch {
	case code == 1 && bits == 16:
		return func(b []byte) float32 {
			return float32(int16(binary.LittleEndian.Uint16(b))) / 32768
		}
	case code == 1 && bits == 8:
		return func(b []byte) float32 {
			return float32(int8(b[0]-128)) / 128
		}
	case code == 1 && bits == 24:
		return func(b []byte) float32 {
			v := int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24) >> 8
			return float32(v) / 8388608
		}
	case code == 1 && bits == 32:
		return func(b []byte) float32 {
			return float32(int32(binary.LittleEndian.Uint32(b))) / 2147483648
		}
	case code == 3 && bits == 32:
		return func(b []byte) float32 {
			return math.Float32frombits(binary.LittleEndian.Uint32(b))
		}
	case code == 3 && bits == 64:
		return func(b []byte) float32 {
			return float32(math.Float64frombits(binary.LittleEndian.Uint64(b)))
		}
	}
	return nil
}
