package decode_test

import (
	"bytes"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
)

func decodeBytes(data []byte) (*audio.Buffer, decode.Info, error) {
	return decode.DecodeWAV(bytes.NewReader(data))
}

// Each format is fed a few hand-picked values whose float result is known
// exactly: silence, half scale, the most negative value, the most positive.
func TestDecodeWAVKnownValues(t *testing.T) {
	tests := []struct {
		name      string
		fmt       chunk
		data      []byte
		want      []float32
		wantCodec string
		wantBits  int
	}{
		{
			name:      "8-bit unsigned",
			fmt:       fmtChunk(codePCM, 1, 44100, 8),
			data:      []byte{128, 192, 0, 255},
			want:      []float32{0, 0.5, -1, 127.0 / 128},
			wantCodec: "PCM", wantBits: 8,
		},
		{
			name:      "16-bit",
			fmt:       fmtChunk(codePCM, 1, 44100, 16),
			data:      pcm16(0, 16384, -32768, 32767),
			want:      []float32{0, 0.5, -1, 32767.0 / 32768},
			wantCodec: "PCM", wantBits: 16,
		},
		{
			name: "24-bit (sign extension)",
			fmt:  fmtChunk(codePCM, 1, 44100, 24),
			data: []byte{
				0x00, 0x00, 0x00, // 0
				0x00, 0x00, 0x40, // +0x400000 = half scale
				0x00, 0x00, 0xC0, // -0x400000
				0x00, 0x00, 0x80, // -0x800000 = most negative
				0xFF, 0xFF, 0x7F, // +0x7FFFFF = most positive
			},
			want:      []float32{0, 0.5, -0.5, -1, 8388607.0 / 8388608},
			wantCodec: "PCM", wantBits: 24,
		},
		{
			name:      "32-bit int",
			fmt:       fmtChunk(codePCM, 1, 44100, 32),
			data:      pcm32(0, 1<<30, -1<<30, math.MinInt32),
			want:      []float32{0, 0.5, -0.5, -1},
			wantCodec: "PCM", wantBits: 32,
		},
		{
			name:      "32-bit float",
			fmt:       fmtChunk(codeFloat, 1, 44100, 32),
			data:      float32s(0, 0.25, -1, 0.75),
			want:      []float32{0, 0.25, -1, 0.75},
			wantCodec: "IEEE float", wantBits: 32,
		},
		{
			name:      "64-bit float",
			fmt:       fmtChunk(codeFloat, 1, 44100, 64),
			data:      float64s(0, 0.25, -1, 0.75),
			want:      []float32{0, 0.25, -1, 0.75},
			wantCodec: "IEEE float", wantBits: 64,
		},
		{
			name:      "extensible 16-bit PCM",
			fmt:       extFmt(codePCM, 1, 44100, 16),
			data:      pcm16(0, 16384, -32768),
			want:      []float32{0, 0.5, -1},
			wantCodec: "PCM", wantBits: 16,
		},
		{
			name:      "extensible 32-bit float",
			fmt:       extFmt(codeFloat, 1, 44100, 32),
			data:      float32s(0, -0.5),
			want:      []float32{0, -0.5},
			wantCodec: "IEEE float", wantBits: 32,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, info := mustDecode(t, riff(tt.fmt, newChunk("data", tt.data)))

			if len(b.Samples) != len(tt.want) {
				t.Fatalf("got %d samples, want %d", len(b.Samples), len(tt.want))
			}
			for i := range tt.want {
				if !closeTo(b.Samples[i], tt.want[i]) {
					t.Errorf("Samples[%d] = %v, want %v", i, b.Samples[i], tt.want[i])
				}
			}
			if info.Codec != tt.wantCodec || info.BitDepth != tt.wantBits {
				t.Errorf("Codec/BitDepth = %q/%d, want %q/%d", info.Codec, info.BitDepth, tt.wantCodec, tt.wantBits)
			}
		})
	}
}

func TestDecodeWAVInfoAndInterleaving(t *testing.T) {
	// 3 stereo frames: left counts up, right counts down.
	data := pcm16(1000, -1000, 2000, -2000, 3000, -3000)
	b, info := mustDecode(t, riff(fmtChunk(codePCM, 2, 48000, 16), newChunk("data", data)))

	if err := b.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	want := decode.Info{
		Format:     "WAV",
		Codec:      "PCM",
		SampleRate: 48000,
		Channels:   2,
		BitDepth:   16,
		Duration:   62500 * time.Nanosecond, // 3 frames / 48000 Hz
		Truncated:  false,
	}
	if info != want {
		t.Errorf("Info = %+v\nwant   %+v", info, want)
	}
	if b.SampleRate != 48000 || b.Channels != 2 || b.Frames() != 3 {
		t.Errorf("buffer = %d Hz, %d ch, %d frames; want 48000, 2, 3", b.SampleRate, b.Channels, b.Frames())
	}
	for f := range 3 {
		left, right := b.Samples[2*f], b.Samples[2*f+1]
		if left <= 0 || right >= 0 || left != -right {
			t.Errorf("frame %d: L=%v R=%v, want L>0, R=-L", f, left, right)
		}
	}
}

// Real files carry JUNK, bext and LIST chunks around fmt and data. The odd
// size of JUNK forces a padding byte; forgetting to skip it misreads every
// chunk after it.
func TestDecodeWAVSkipsOtherChunks(t *testing.T) {
	file := riff(
		newChunk("JUNK", []byte{1, 2, 3}), // odd size: padding byte follows
		fmtChunk(codePCM, 1, 44100, 16),
		newChunk("LIST", []byte("INFOISFT\x05\x00\x00\x00Snip\x00")),
		newChunk("data", pcm16(0, 16384)),
		newChunk("LIST", []byte("ignored after data")),
	)
	b, _ := mustDecode(t, file)

	if len(b.Samples) != 2 || b.Samples[1] != 0.5 {
		t.Errorf("Samples = %v, want [0 0.5]", b.Samples)
	}
}

// A sine from testsignal, written as 16-bit and read back, must match the
// original within one quantisation step (1/32768).
func TestDecodeWAVRoundTripSine(t *testing.T) {
	src := testsignal.Sine(1000, 0.8, 44100, 2, 100*time.Millisecond)
	file := riff(fmtChunk(codePCM, 2, 44100, 16), newChunk("data", encode16(src.Samples)))

	b, info := mustDecode(t, file)

	if b.Frames() != src.Frames() || info.Duration != src.Duration() {
		t.Fatalf("got %d frames / %v, want %d / %v", b.Frames(), info.Duration, src.Frames(), src.Duration())
	}
	const step = 1.0 / 32768
	for i := range src.Samples {
		if d := math.Abs(float64(b.Samples[i] - src.Samples[i])); d > step {
			t.Fatalf("Samples[%d] = %v, want %v (±%v)", i, b.Samples[i], src.Samples[i], step)
		}
	}
}

// Option A: a data chunk that ends early (crashed recorder, cut download)
// still opens. Whole frames are kept, a half frame at the end is dropped,
// and Info.Truncated tells the UI.
func TestDecodeWAVTruncatedData(t *testing.T) {
	frames := pcm16(100, -100, 200, -200, 300, -300, 400, -400) // 4 stereo frames

	t.Run("file ends mid-frame", func(t *testing.T) {
		declared := chunk{id: "data", size: 40, data: frames} // header claims 10 frames
		file := riff(fmtChunk(codePCM, 2, 44100, 16), declared)
		file = append(file, 0x12, 0x34) // half of a 5th frame

		b, info := mustDecode(t, file)
		if b.Frames() != 4 || !info.Truncated {
			t.Errorf("got %d frames, Truncated=%v; want 4, true", b.Frames(), info.Truncated)
		}
		if err := b.Validate(); err != nil {
			t.Errorf("Validate() = %v", err)
		}
	})

	t.Run("absurd declared size", func(t *testing.T) {
		// 0xFFFFFFFF bytes ≈ 4 GB. Allocating that up front would crash Snip.
		declared := chunk{id: "data", size: math.MaxUint32, data: frames}
		b, info := mustDecode(t, riff(fmtChunk(codePCM, 2, 44100, 16), declared))
		if b.Frames() != 4 || !info.Truncated {
			t.Errorf("got %d frames, Truncated=%v; want 4, true", b.Frames(), info.Truncated)
		}
	})

	t.Run("complete file is not truncated", func(t *testing.T) {
		_, info := mustDecode(t, riff(fmtChunk(codePCM, 2, 44100, 16), newChunk("data", frames)))
		if info.Truncated {
			t.Error("Truncated = true for a complete file")
		}
	})
}

func TestDecodeWAVErrors(t *testing.T) {
	good := fmtChunk(codePCM, 1, 44100, 16)
	someData := newChunk("data", pcm16(0, 1, 2, 3))
	valid := riff(good, someData)

	tests := []struct {
		name string
		file []byte
		want error
	}{
		// header
		{"empty input", nil, decode.ErrCorrupt},
		{"header cut short", []byte("RIFF\x24\x00"), decode.ErrCorrupt},
		{"not RIFF (MP3 with ID3 tag)", []byte("ID3\x04\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00"), decode.ErrUnsupported},
		{"RIFF but not WAVE (AVI)", []byte("RIFF\x04\x00\x00\x00AVI "), decode.ErrUnsupported},

		// chunk order and presence
		{"data before fmt", riff(someData, good), decode.ErrCorrupt},
		{"no data chunk", riff(good), decode.ErrCorrupt},
		{"no chunks at all", riff(), decode.ErrCorrupt},
		{"file ends inside fmt", valid[:20+8], decode.ErrCorrupt},

		// fmt chunk size
		{"fmt too small", riff(newChunk("fmt ", good.data[:14]), someData), decode.ErrCorrupt},
		{"fmt absurdly large", riff(chunk{id: "fmt ", size: 0xFFFFFFF0, data: good.data}), decode.ErrCorrupt},
		{"extensible fmt without extension", riff(rawFmt(codeExtensible, 1, 44100, 2, 16), someData), decode.ErrCorrupt},

		// codecs we don't support
		{"ADPCM", riff(fmtChunk(codeADPCM, 1, 44100, 4), someData), decode.ErrUnsupported},
		{"mu-law", riff(fmtChunk(codeMuLaw, 1, 8000, 8), someData), decode.ErrUnsupported},
		{"extensible ADPCM", riff(extFmt(codeADPCM, 1, 44100, 16), someData), decode.ErrUnsupported},
		{"12-bit PCM", riff(rawFmt(codePCM, 1, 44100, 2, 12), someData), decode.ErrUnsupported},
		{"16-bit float", riff(fmtChunk(codeFloat, 1, 44100, 16), someData), decode.ErrUnsupported},
		{"9 channels", riff(fmtChunk(codePCM, 9, 44100, 16), someData), decode.ErrUnsupported},

		// impossible values
		{"0 channels", riff(rawFmt(codePCM, 0, 44100, 2, 16), someData), decode.ErrCorrupt},
		{"0 sample rate", riff(fmtChunk(codePCM, 1, 0, 16), someData), decode.ErrCorrupt},
		{"block align mismatch", riff(rawFmt(codePCM, 2, 44100, 3, 16), someData), decode.ErrCorrupt},
		{"no whole frame of audio", riff(good, newChunk("data", []byte{1})), decode.ErrCorrupt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _, err := decodeBytes(tt.file)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if b != nil {
				t.Error("buffer is not nil on error")
			}
		})
	}
}

// FuzzDecodeWAV feeds random and mutated files to the decoder. Whatever
// the input, it must never panic, and it must either return a valid
// buffer or one of our two sentinel errors.
//
// go test runs only the seeds below. To search for new crashing inputs:
//
//	go test -fuzz=FuzzDecodeWAV -fuzztime=30s ./internal/audio/decode/
func FuzzDecodeWAV(f *testing.F) {
	f.Add(riff(fmtChunk(codePCM, 2, 44100, 16), newChunk("data", pcm16(1, 2, 3, 4))))
	f.Add(riff(fmtChunk(codePCM, 1, 44100, 24), newChunk("data", []byte{1, 2, 3, 4, 5, 6})))
	f.Add(riff(fmtChunk(codePCM, 1, 8000, 8), newChunk("data", []byte{1, 2, 3})))
	f.Add(riff(extFmt(codeFloat, 1, 48000, 32), newChunk("data", float32s(0.5))))
	f.Add(riff(fmtChunk(codeFloat, 1, 48000, 64), newChunk("data", float64s(0.5))))
	f.Add(riff(newChunk("JUNK", []byte{1}), fmtChunk(codePCM, 1, 44100, 16), newChunk("data", pcm16(1))))
	f.Add([]byte("RIFF\x00\x00\x00\x00WAVE"))

	f.Fuzz(func(t *testing.T, data []byte) {
		b, _, err := decodeBytes(data)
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
