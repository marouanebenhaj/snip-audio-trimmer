package decode_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
)

// writeTemp writes data to a file in a fresh temp folder that the testing
// package deletes after the test, and returns its path.
func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenWAV(t *testing.T) {
	path := writeTemp(t, "tone.wav", riff(fmtChunk(codePCM, 2, 44100, 16), newChunk("data", pcm16(1, 2, 3, 4))))

	b, info, err := decode.Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if b == nil || b.Frames() != 2 || info.Format != "WAV" {
		t.Errorf("got %v frames / format %q, want 2 / WAV", b, info.Format)
	}
}

// Sniffing looks at the content, not the name: a WAV called .mp3 still opens.
func TestOpenIgnoresExtension(t *testing.T) {
	path := writeTemp(t, "misnamed.mp3", riff(fmtChunk(codePCM, 1, 44100, 16), newChunk("data", pcm16(1, 2))))

	if _, info, err := decode.Open(path); err != nil || info.Format != "WAV" {
		t.Errorf("Open() = format %q, error %v; want WAV, nil", info.Format, err)
	}
}

func TestOpenErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		_, _, err := decode.Open(filepath.Join(t.TempDir(), "nope.wav"))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("error = %v, want one wrapping fs.ErrNotExist", err)
		}
	})

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"text file", []byte("hello, this is not audio at all"), decode.ErrUnsupported},
		{"empty file", nil, decode.ErrUnsupported},
		{"shorter than a header", []byte("RIFF"), decode.ErrUnsupported},
		{"broken WAV", riff(fmtChunk(codePCM, 1, 44100, 16)), decode.ErrCorrupt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _, err := decode.Open(writeTemp(t, "file.wav", tt.data))
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if b != nil {
				t.Error("buffer is not nil on error")
			}
		})
	}
}

func TestOpenMP3(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		channels int
	}{
		{"starts with an ID3 tag", "sine-mono.mp3", 1},
		{"starts with a frame", "sine-stereo.mp3", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Saved as .wav on purpose: Open must look at the content.
			path := writeTemp(t, "really-an-mp3.wav", readTestdata(t, tt.file))
			b, info, err := decode.Open(path)
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}
			if info.Format != "MP3" || b.Channels != tt.channels {
				t.Errorf("got format %q / %d ch, want MP3 / %d ch", info.Format, b.Channels, tt.channels)
			}
		})
	}
}

func TestOpenUnknownStillUnsupported(t *testing.T) {
	// An 0xFF byte alone must not be mistaken for an MP3 frame.
	for _, data := range [][]byte{{0xFF}, {0xFF, 0xFB}, []byte("\xff\xd8\xff\xe0JFIF")} {
		_, _, err := decode.Open(writeTemp(t, "file.bin", data))
		if !errors.Is(err, decode.ErrUnsupported) {
			t.Errorf("Open(% x) error = %v, want ErrUnsupported", data, err)
		}
	}
}

func TestOpenFLAC(t *testing.T) {
	f := newTestFLAC(t, 2, 24, 48000, 200*time.Millisecond)
	// Saved as .mp3 on purpose: Open must look at the content.
	b, info, err := decode.Open(writeTemp(t, "really-a-flac.mp3", f.data))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if info.Format != "FLAC" || b.Channels != 2 || info.BitDepth != 24 {
		t.Errorf("got %s / %d ch / %d-bit, want FLAC / 2 ch / 24-bit", info.Format, b.Channels, info.BitDepth)
	}
}
