package decode_test

import (
	"bytes"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

// FLAC test files are made in code with the encoder that comes with
// mewkiz/flac, so no FLAC files live in the repo.

// flacBlockSize is the number of frames per FLAC block the tests use.
const flacBlockSize = 4096

// quantize turns float samples in [-1, 1] into integers of the given bit
// depth, the values a FLAC file stores.
func quantize(b *audio.Buffer, bits int) []int32 {
	max := float64(int64(1)<<(bits-1) - 1)
	ints := make([]int32, len(b.Samples))
	for i, s := range b.Samples {
		ints[i] = int32(math.Round(float64(s) * max))
	}
	return ints
}

// encodeFLAC encodes interleaved integer samples as a FLAC stream.
// nsamples is the total length written in STREAMINFO (frames per channel);
// tests can lie about it to simulate a file that ends early.
func encodeFLAC(t testing.TB, ints []int32, channels, bits, sampleRate int, nsamples uint64) []byte {
	t.Helper()
	var out bytes.Buffer
	info := &meta.StreamInfo{
		BlockSizeMin:  16,
		BlockSizeMax:  flacBlockSize,
		SampleRate:    uint32(sampleRate),
		NChannels:     uint8(channels),
		BitsPerSample: uint8(bits),
		NSamples:      nsamples,
	}
	enc, err := flac.NewEncoder(&out, info)
	if err != nil {
		t.Fatal(err)
	}
	assignment := frame.ChannelsMono
	if channels == 2 {
		assignment = frame.ChannelsLR
	}
	frames := len(ints) / channels
	for start := 0; start < frames; start += flacBlockSize {
		n := min(flacBlockSize, frames-start)
		f := &frame.Frame{
			Header: frame.Header{
				HasFixedBlockSize: true,
				BlockSize:         uint16(n),
				SampleRate:        uint32(sampleRate),
				Channels:          assignment,
				BitsPerSample:     uint8(bits),
			},
		}
		for ch := range channels {
			s := make([]int32, n)
			for i := range n {
				s[i] = ints[(start+i)*channels+ch]
			}
			f.Subframes = append(f.Subframes, &frame.Subframe{
				SubHeader: frame.SubHeader{Pred: frame.PredVerbatim},
				Samples:   s,
				NSamples:  n,
			})
		}
		if err := enc.WriteFrame(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// testFLAC is a FLAC stream together with the samples it holds.
type testFLAC struct {
	data     []byte
	ints     []int32 // interleaved
	channels int
	bits     int
	rate     int
}

// newTestFLAC encodes d of audio: a sine for mono; for stereo, a sine on
// the left and noise on the right, so swapped channels can't go unnoticed.
func newTestFLAC(t testing.TB, channels, bits, rate int, d time.Duration) testFLAC {
	t.Helper()
	src := testsignal.Sine(440, 0.8, rate, channels, d)
	if channels == 2 {
		noise := testsignal.Noise(0.5, 1, rate, 1, d)
		for i := range noise.Samples {
			src.Samples[2*i+1] = noise.Samples[i]
		}
	}
	ints := quantize(src, bits)
	frames := uint64(len(ints) / channels)
	return testFLAC{
		data:     encodeFLAC(t, ints, channels, bits, rate, frames),
		ints:     ints,
		channels: channels,
		bits:     bits,
		rate:     rate,
	}
}

// checkSamples compares decoded samples with the first len(got) integers
// the file was made from. FLAC is lossless and dividing by a power of two
// is exact, so the comparison is exact too.
func checkSamples(t *testing.T, got []float32, ints []int32, bits int) {
	t.Helper()
	if len(got) > len(ints) {
		t.Fatalf("decoded %d samples, the file only has %d", len(got), len(ints))
	}
	scale := float32(int64(1) << (bits - 1))
	for i, g := range got {
		if want := float32(ints[i]) / scale; g != want {
			t.Fatalf("sample %d = %v, want %v (int %d)", i, g, want, ints[i])
		}
	}
}

func TestDecodeFLACRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		channels int
		bits     int
		rate     int
	}{
		{"8-bit mono", 1, 8, 22050},
		{"16-bit mono", 1, 16, 44100},
		{"16-bit stereo", 2, 16, 44100},
		{"20-bit stereo", 2, 20, 48000},
		{"24-bit stereo", 2, 24, 96000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 0.3 s is not a whole number of blocks: the last block is shorter.
			f := newTestFLAC(t, tt.channels, tt.bits, tt.rate, 300*time.Millisecond)
			b, info, err := decode.DecodeFLAC(bytes.NewReader(f.data))
			if err != nil {
				t.Fatalf("DecodeFLAC() error = %v", err)
			}
			if err := b.Validate(); err != nil {
				t.Fatalf("invalid buffer: %v", err)
			}
			if len(b.Samples) != len(f.ints) {
				t.Fatalf("decoded %d samples, want %d", len(b.Samples), len(f.ints))
			}
			checkSamples(t, b.Samples, f.ints, tt.bits)

			want := decode.Info{
				Format:     "FLAC",
				Codec:      "Lossless",
				SampleRate: tt.rate,
				Channels:   tt.channels,
				BitDepth:   tt.bits,
				Duration:   b.Duration(),
			}
			if info != want {
				t.Errorf("info = %+v, want %+v", info, want)
			}
			if b.Channels != tt.channels || b.SampleRate != tt.rate {
				t.Errorf("buffer is %d ch / %d Hz, want %d ch / %d Hz", b.Channels, b.SampleRate, tt.channels, tt.rate)
			}
			if d := b.Duration(); d != 300*time.Millisecond {
				t.Errorf("duration = %v, want 300ms", d)
			}
		})
	}
}

func TestDecodeFLACCutOff(t *testing.T) {
	f := newTestFLAC(t, 2, 16, 44100, time.Second)

	// A download that stopped partway: the whole blocks before the cut are kept.
	b, info, err := decode.DecodeFLAC(bytes.NewReader(f.data[:len(f.data)*6/10]))
	if err != nil {
		t.Fatalf("DecodeFLAC() error = %v", err)
	}
	if !info.Truncated {
		t.Error("Truncated = false, want true")
	}
	if b.Frames() == 0 || b.Frames() >= len(f.ints)/2 {
		t.Errorf("got %d frames, want some but fewer than %d", b.Frames(), len(f.ints)/2)
	}
	if b.Frames()%flacBlockSize != 0 {
		t.Errorf("got %d frames, want whole blocks of %d", b.Frames(), flacBlockSize)
	}
	checkSamples(t, b.Samples, f.ints, 16)
}

func TestDecodeFLACShorterThanHeader(t *testing.T) {
	// The file ends exactly after a block, but STREAMINFO promises more:
	// all the audio is there, and the user is told the file is incomplete.
	src := testsignal.Sine(440, 0.5, 44100, 1, 200*time.Millisecond)
	ints := quantize(src, 16)
	data := encodeFLAC(t, ints, 1, 16, 44100, uint64(len(ints))*2)

	b, info, err := decode.DecodeFLAC(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("DecodeFLAC() error = %v", err)
	}
	if !info.Truncated {
		t.Error("Truncated = false, want true")
	}
	if len(b.Samples) != len(ints) {
		t.Errorf("decoded %d samples, want %d", len(b.Samples), len(ints))
	}
}

func TestDecodeFLACUnknownLength(t *testing.T) {
	// NSamples = 0 means "unknown" in STREAMINFO: not a truncation.
	src := testsignal.Sine(440, 0.5, 44100, 1, 200*time.Millisecond)
	data := encodeFLAC(t, quantize(src, 16), 1, 16, 44100, 0)

	_, info, err := decode.DecodeFLAC(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("DecodeFLAC() error = %v", err)
	}
	if info.Truncated {
		t.Error("Truncated = true, want false")
	}
}

func TestDecodeFLACErrors(t *testing.T) {
	good := newTestFLAC(t, 1, 16, 44100, 100*time.Millisecond).data
	headerOnly := encodeFLAC(t, nil, 1, 16, 44100, 0) // "fLaC" + STREAMINFO, no audio

	// Damage the first audio frame: its checksum no longer matches.
	badFirstFrame := append([]byte{}, good...)
	badFirstFrame[len(headerOnly)+20] ^= 0xFF

	tests := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"marker only", []byte("fLaC")},
		{"marker, then garbage", append([]byte("fLaC"), bytes.Repeat([]byte("junk"), 100)...)},
		{"STREAMINFO cut short", headerOnly[:20]},
		{"no audio frames", headerOnly},
		{"first frame damaged", badFirstFrame},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _, err := decode.DecodeFLAC(bytes.NewReader(tt.data))
			if !errors.Is(err, decode.ErrCorrupt) {
				t.Errorf("error = %v, want one wrapping ErrCorrupt", err)
			}
			if b != nil {
				t.Error("buffer is not nil on error")
			}
		})
	}
}

func FuzzDecodeFLAC(f *testing.F) {
	f.Add(newTestFLAC(f, 1, 16, 44100, 50*time.Millisecond).data)
	f.Add(newTestFLAC(f, 2, 24, 48000, 50*time.Millisecond).data)
	f.Add([]byte("fLaC"))

	f.Fuzz(func(t *testing.T, data []byte) {
		b, _, err := decode.DecodeFLAC(bytes.NewReader(data))
		if err != nil {
			if !errors.Is(err, decode.ErrCorrupt) && !errors.Is(err, decode.ErrUnsupported) {
				t.Fatalf("error %v wraps neither ErrCorrupt nor ErrUnsupported", err)
			}
			return
		}
		if b == nil || b.Frames() == 0 {
			t.Fatal("no error, but no audio either")
		}
		if err := b.Validate(); err != nil {
			t.Fatalf("decoded buffer is invalid: %v", err)
		}
	})
}
