package decode_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
)

// The MP3 test files are code-generated tones (no recorded audio), made with:
//
//	ffmpeg -f lavfi -i "sine=frequency=1000:sample_rate=44100:duration=1" \
//	  -ac 1 -c:a libmp3lame -b:a 64k -id3v2_version 4 \
//	  -metadata title="Snip test tone" sine-mono.mp3
//
//	ffmpeg -f lavfi -i "sine=frequency=440:sample_rate=48000:duration=1" \
//	  -f lavfi -i "sine=frequency=1000:sample_rate=48000:duration=1" \
//	  -filter_complex "[0][1]amerge=inputs=2" -c:a libmp3lame -b:a 96k \
//	  -id3v2_version 0 -write_xing 0 sine-stereo.mp3
//
// sine-mono.mp3 starts with an ID3v2 tag; sine-stereo.mp3 starts directly
// with a frame (left 440 Hz, right 1000 Hz).

func readTestdata(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// frequency estimates the frequency of a sine in one channel by counting
// upward zero crossings in the middle of the signal (MP3 is lossy, so the
// samples can't be compared exactly).
func frequency(b *audio.Buffer, channel int) float64 {
	frames := b.Frames()
	from, to := frames/4, frames*3/4 // skip the encoder delay and the end
	crossings := 0
	prev := b.Samples[from*b.Channels+channel]
	for i := from + 1; i < to; i++ {
		cur := b.Samples[i*b.Channels+channel]
		if prev < 0 && cur >= 0 {
			crossings++
		}
		prev = cur
	}
	seconds := float64(to-from) / float64(b.SampleRate)
	return float64(crossings) / seconds
}

func TestDecodeMP3Mono(t *testing.T) {
	b, info, err := decode.DecodeMP3(bytes.NewReader(readTestdata(t, "sine-mono.mp3")))
	if err != nil {
		t.Fatalf("DecodeMP3() error = %v", err)
	}
	if err := b.Validate(); err != nil {
		t.Fatalf("invalid buffer: %v", err)
	}

	want := decode.Info{Format: "MP3", Codec: "MPEG Layer III", SampleRate: 44100, Channels: 1, BitDepth: 0}
	got := info
	got.Duration = 0 // checked separately: the encoder adds a little silence
	if got != want {
		t.Errorf("info = %+v, want %+v", got, want)
	}
	if b.Channels != 1 || b.SampleRate != 44100 {
		t.Errorf("buffer is %d ch / %d Hz, want 1 ch / 44100 Hz", b.Channels, b.SampleRate)
	}
	if info.Duration < time.Second || info.Duration > 1100*time.Millisecond {
		t.Errorf("duration = %v, want 1s to 1.1s", info.Duration)
	}
	if f := frequency(b, 0); f < 980 || f > 1020 {
		t.Errorf("frequency = %.1f Hz, want about 1000 Hz", f)
	}
}

func TestDecodeMP3Stereo(t *testing.T) {
	b, info, err := decode.DecodeMP3(bytes.NewReader(readTestdata(t, "sine-stereo.mp3")))
	if err != nil {
		t.Fatalf("DecodeMP3() error = %v", err)
	}
	if info.Channels != 2 || b.Channels != 2 || info.SampleRate != 48000 {
		t.Fatalf("got %d ch / %d Hz, want 2 ch / 48000 Hz", info.Channels, info.SampleRate)
	}
	// Left and right carry different tones, so a mix-up of the interleaving
	// (or dropping a channel) shows up here.
	if f := frequency(b, 0); f < 430 || f > 450 {
		t.Errorf("left frequency = %.1f Hz, want about 440 Hz", f)
	}
	if f := frequency(b, 1); f < 980 || f > 1020 {
		t.Errorf("right frequency = %.1f Hz, want about 1000 Hz", f)
	}
}

func TestDecodeMP3CutOff(t *testing.T) {
	data := readTestdata(t, "sine-mono.mp3")
	full, _, err := decode.DecodeMP3(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	// A download that stopped halfway: the audio up to the cut is kept.
	half, _, err := decode.DecodeMP3(bytes.NewReader(data[:len(data)/2]))
	if err != nil {
		t.Fatalf("DecodeMP3(half) error = %v", err)
	}
	if half.Frames() == 0 || half.Frames() >= full.Frames() {
		t.Errorf("half file gave %d frames, full file %d", half.Frames(), full.Frames())
	}
}

func TestDecodeMP3Errors(t *testing.T) {
	mono := readTestdata(t, "sine-mono.mp3")
	tagOnly := mono[:id3End(mono)]

	tests := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"ID3 tag only", tagOnly},
		{"ID3 tag, then garbage", append(append([]byte{}, tagOnly...), bytes.Repeat([]byte("junk"), 100)...)},
		{"ID3 size beyond the file", []byte("ID3\x04\x00\x00\x7f\x7f\x7f\x7f")},
		{"frame header only", []byte{0xFF, 0xFB, 0x90, 0x64}},
		{"Layer II frame", append([]byte{0xFF, 0xFD, 0x90, 0x64}, make([]byte, 500)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _, err := decode.DecodeMP3(bytes.NewReader(tt.data))
			if !errors.Is(err, decode.ErrCorrupt) {
				t.Errorf("error = %v, want one wrapping ErrCorrupt", err)
			}
			if b != nil {
				t.Error("buffer is not nil on error")
			}
		})
	}
}

// id3End returns where the ID3v2 tag at the start of data ends.
func id3End(data []byte) int {
	size := int(data[6])<<21 | int(data[7])<<14 | int(data[8])<<7 | int(data[9])
	return 10 + size
}

func FuzzDecodeMP3(f *testing.F) {
	f.Add(readTestdata(f, "sine-mono.mp3"))
	f.Add(readTestdata(f, "sine-stereo.mp3")[:2000])
	f.Add([]byte{0xFF, 0xFB, 0x90, 0x64})
	f.Add([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"))

	f.Fuzz(func(t *testing.T, data []byte) {
		b, _, err := decode.DecodeMP3(bytes.NewReader(data))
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
