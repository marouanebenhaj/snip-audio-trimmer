package main

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/session"
)

func TestExplainPicksMessageBySentinel(t *testing.T) {
	tests := []struct {
		err       error
		wantTitle string
	}{
		{&fs.PathError{Op: "open", Path: "x.wav", Err: fs.ErrNotExist}, "File not found"},
		{&fs.PathError{Op: "open", Path: "x.wav", Err: fs.ErrPermission}, "No permission"},
		{fmt.Errorf("%w: format code 2 with 4 bits", decode.ErrUnsupported), "Unsupported file"},
		{fmt.Errorf("%w: no data chunk", decode.ErrCorrupt), "Damaged file"},
		{fmt.Errorf("disk on fire"), "Couldn't open file"},
	}
	for _, tt := range tests {
		t.Run(tt.wantTitle, func(t *testing.T) {
			got := explain("x.wav", tt.err)
			if got.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", got.Title, tt.wantTitle)
			}
			if !strings.Contains(got.Detail, `"x.wav"`) {
				t.Errorf("Detail %q doesn't name the file", got.Detail)
			}
			if got.Technical != tt.err.Error() {
				t.Errorf("Technical = %q, want the original error %q", got.Technical, tt.err.Error())
			}
		})
	}
}

// The frontend splits Error() on newlines into title, detail, technical.
func TestUserErrorFormat(t *testing.T) {
	e := userError{"Title", "Detail.", "tech: info"}
	if got := strings.Split(e.Error(), "\n"); len(got) != 3 || got[0] != "Title" || got[2] != "tech: info" {
		t.Errorf("Error() parts = %q, want [Title Detail. tech: info]", got)
	}
}

func TestNewFileInfo(t *testing.T) {
	f := session.File{
		Path: `C:\music\take 3.wav`,
		Size: 1234,
		Info: decode.Info{
			Format: "WAV", Codec: "PCM", SampleRate: 48000, Channels: 2, BitDepth: 24,
			Duration: 1500 * time.Millisecond, Truncated: true,
		},
		Buffer: &audio.Buffer{Samples: make([]float32, 144000), SampleRate: 48000, Channels: 2},
	}
	got := newFileInfo(f)
	want := FileInfo{
		Name: "take 3.wav", Path: `C:\music\take 3.wav`, SizeBytes: 1234,
		Format: "WAV", Codec: "PCM", SampleRate: 48000, Channels: 2, BitDepth: 24,
		Frames: 72000, DurationMs: 1500, Truncated: true,
	}
	if got != want {
		t.Errorf("newFileInfo() =\n%+v\nwant\n%+v", got, want)
	}
}
