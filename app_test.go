package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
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

func TestFileFilters(t *testing.T) {
	got := fileFilters()
	want := []string{
		"All audio (*.wav, *.wave, *.flac, *.mp3)|*.wav;*.wave;*.flac;*.mp3",
		"WAV audio (*.wav, *.wave)|*.wav;*.wave",
		"FLAC audio (*.flac)|*.flac",
		"MP3 audio (*.mp3)|*.mp3",
		"All files (*.*)|*.*",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d filters, want %d: %+v", len(got), len(want), got)
	}
	for i, f := range got {
		if s := f.DisplayName + "|" + f.Pattern; s != want[i] {
			t.Errorf("filter %d = %q, want %q", i, s, want[i])
		}
	}
}

func TestSupportedNames(t *testing.T) {
	if got := supportedNames(); got != "WAV, FLAC and MP3" {
		t.Errorf("supportedNames() = %q, want %q", got, "WAV, FLAC and MP3")
	}
	got := explain("x.ogg", fmt.Errorf("%w: unknown file type", decode.ErrUnsupported))
	if !strings.Contains(got.Detail, "WAV, FLAC and MP3") {
		t.Errorf("unsupported message %q doesn't list the formats", got.Detail)
	}
}

// openTone writes a 1-second 16-bit stereo WAV (a 440 Hz sine at half
// volume) and opens it in a's session.
func openTone(t *testing.T, a *App) {
	t.Helper()
	src := testsignal.Sine(440, 0.5, 48000, 2, time.Second)
	var data []byte
	for _, s := range src.Samples {
		data = binary.LittleEndian.AppendUint16(data, uint16(int16(s*32767)))
	}
	var b []byte
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(data)))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1) // PCM
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint32(b, 48000)
	b = binary.LittleEndian.AppendUint32(b, 48000*4)
	b = binary.LittleEndian.AppendUint16(b, 4)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(data)))
	b = append(b, data...)

	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.OpenPath(path); err != nil {
		t.Fatal(err)
	}
}

func TestWaveform(t *testing.T) {
	a := NewApp()
	openTone(t, a)

	w, err := a.Waveform(0, 48000, 1000)
	if err != nil {
		t.Fatalf("Waveform() error = %v", err)
	}
	if w.Start != 0 || w.End != 48000 || w.Columns != 1000 {
		t.Errorf("Start, End, Columns = %d, %d, %d; want 0, 48000, 1000", w.Start, w.End, w.Columns)
	}
	if len(w.Channels) != 2 {
		t.Fatalf("got %d channels, want 2", len(w.Channels))
	}
	for ch, c := range w.Channels {
		if len(c) != 2*1000 {
			t.Fatalf("channel %d has %d values, want 2 per column (2000)", ch, len(c))
		}
		for i := 0; i < len(c); i += 2 {
			if c[i] > c[i+1] {
				t.Fatalf("channel %d, column %d: min %d > max %d", ch, i/2, c[i], c[i+1])
			}
		}
		// 48 frames per column, a 440 Hz sine at 0.5: every column holds
		// part of a cycle; the loudest columns reach about ±0.5 · 127 ≈ ±64.
		if lo, hi := slices.Min(c), slices.Max(c); lo < -65 || lo > -62 || hi < 62 || hi > 65 {
			t.Errorf("channel %d spans %d…%d, want about -64…64", ch, lo, hi)
		}
	}
}

func TestWaveformFewerFramesThanColumns(t *testing.T) {
	a := NewApp()
	openTone(t, a)
	w, err := a.Waveform(100, 110, 500)
	if err != nil {
		t.Fatal(err)
	}
	if w.Columns != 10 || len(w.Channels[0]) != 20 {
		t.Errorf("Columns = %d with %d values, want 10 columns (20 values)", w.Columns, len(w.Channels[0]))
	}
}

func TestWaveformErrors(t *testing.T) {
	a := NewApp()
	if _, err := a.Waveform(0, 100, 10); err == nil {
		t.Error("no file open: want an error")
	}
	openTone(t, a)
	for _, tt := range []struct{ start, end, columns int }{
		{-1, 100, 10},     // before the start
		{0, 48001, 10},    // past the end
		{500, 500, 10},    // empty
		{600, 500, 10},    // reversed
		{0, 100, 0},       // no columns
		{0, 48000, 16385}, // too many columns
	} {
		if _, err := a.Waveform(tt.start, tt.end, tt.columns); err == nil {
			t.Errorf("Waveform(%d, %d, %d): want an error", tt.start, tt.end, tt.columns)
		}
	}
}

func TestSnapToZeroCrossing(t *testing.T) {
	a := NewApp()
	openTone(t, a)
	f, _ := a.session.Current()
	s := f.Buffer.Samples // stereo, L R per frame; both channels equal
	crosses := func(fr int) bool { return (s[2*(fr-1)] < 0) != (s[2*fr] < 0) }

	// 440 Hz at 48 kHz crosses zero about every 54.5 frames.
	for _, frame := range []int{10, 100, 1000, 30000} {
		got, err := a.SnapToZeroCrossing(frame, 60)
		if err != nil {
			t.Fatalf("SnapToZeroCrossing(%d, 60): %v", frame, err)
		}
		if got < frame-60 || got > frame+60 || !crosses(got) {
			t.Errorf("SnapToZeroCrossing(%d, 60) = %d: not a crossing within 60 frames", frame, got)
		}
	}
	// maxDist 0: only the frame itself.
	if got, _ := a.SnapToZeroCrossing(10, 0); got != 10 {
		t.Errorf("SnapToZeroCrossing(10, 0) = %d, want 10", got)
	}
	// The end of the file is a valid frame.
	if _, err := a.SnapToZeroCrossing(48000, 10); err != nil {
		t.Errorf("SnapToZeroCrossing(48000, 10): %v", err)
	}
}

// A huge maxDist is capped at maxSnapMs (2400 frames at 48 kHz): the
// result can never be further away than that.
func TestSnapToZeroCrossingCap(t *testing.T) {
	a := NewApp()
	path := filepath.Join(t.TempDir(), "silence.wav")
	writeSilentWAV(t, path, 48000)
	if _, err := a.OpenPath(path); err != nil {
		t.Fatal(err)
	}
	// Silence everywhere except one crossing at frame 10000.
	f, _ := a.session.Current()
	f.Buffer.Samples[9999] = -0.5
	if got, _ := a.SnapToZeroCrossing(5000, 1<<30); got != 5000 {
		t.Errorf("crossing 4999 frames away was found (%d): maxDist not capped", got)
	}
	if got, _ := a.SnapToZeroCrossing(8000, 1<<30); got != 9999 {
		t.Errorf("crossing 1999 frames away: got %d, want 9999", got)
	}
}

func TestSnapToZeroCrossingErrors(t *testing.T) {
	a := NewApp()
	if _, err := a.SnapToZeroCrossing(0, 10); err == nil {
		t.Error("no file open: want an error")
	}
	openTone(t, a)
	for _, tt := range []struct{ frame, maxDist int }{
		{-1, 10},    // before the start
		{48001, 10}, // past the end
		{100, -1},   // negative distance
	} {
		if _, err := a.SnapToZeroCrossing(tt.frame, tt.maxDist); err == nil {
			t.Errorf("SnapToZeroCrossing(%d, %d): want an error", tt.frame, tt.maxDist)
		}
	}
}

// writeSilentWAV writes frames frames of 16-bit mono silence at 48 kHz.
func writeSilentWAV(t *testing.T, path string, frames int) {
	t.Helper()
	data := make([]byte, 2*frames)
	var b []byte
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(data)))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1) // PCM
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint32(b, 48000)
	b = binary.LittleEndian.AppendUint32(b, 48000*2)
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(data)))
	b = append(b, data...)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestToInt8(t *testing.T) {
	for _, tt := range []struct {
		in   float32
		want int8
	}{
		{0, 0},
		{1, 127},
		{-1, -127},
		{0.5, 64}, // 63.5 rounds away from zero
		{-0.5, -64},
		{0.004, 1}, // 0.508
		{0.003, 0}, // 0.381
		{1.5, 127}, // float WAVs can exceed ±1: clipped
		{-3, -127},
	} {
		if got := toInt8(tt.in); got != tt.want {
			t.Errorf("toInt8(%v) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// The frontend reads the peaks as arrays of numbers. ([]int8 marshals to
// [-64,64,…]; a []byte/[]uint8 field would become a base64 string.)
func TestWaveformJSON(t *testing.T) {
	w := WaveformData{Start: 0, End: 2, Columns: 1, Channels: [][]int8{{-64, 64}}}
	got, err := json.Marshal(w)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"start":0,"end":2,"columns":1,"channels":[[-64,64]]}`
	if string(got) != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}
