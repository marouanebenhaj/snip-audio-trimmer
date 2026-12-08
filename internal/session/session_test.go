package session_test

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/testsignal"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/session"
)

// writeWAV writes a 16-bit PCM WAV with a 100 ms sine to a temp file and
// returns its path and size in bytes.
func writeWAV(t *testing.T, name string, channels int) (string, int64) {
	t.Helper()
	src := testsignal.Sine(440, 0.5, 44100, channels, 100*time.Millisecond)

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
	b = binary.LittleEndian.AppendUint16(b, uint16(channels))
	b = binary.LittleEndian.AppendUint32(b, 44100)
	b = binary.LittleEndian.AppendUint32(b, uint32(44100*channels*2))
	b = binary.LittleEndian.AppendUint16(b, uint16(channels*2))
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(data)))
	b = append(b, data...)

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, int64(len(b))
}

func TestZeroSessionIsEmpty(t *testing.T) {
	var s session.Session
	if _, ok := s.Current(); ok {
		t.Error("Current() reports a file on a new session")
	}
}

func TestOpenLoadsFile(t *testing.T) {
	path, size := writeWAV(t, "tone.wav", 2)
	var s session.Session

	f, err := s.Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if f.Path != path || f.Size != size {
		t.Errorf("Path/Size = %q/%d, want %q/%d", f.Path, f.Size, path, size)
	}
	if f.Info.Format != "WAV" || f.Info.Channels != 2 || f.Buffer.Frames() != 4410 {
		t.Errorf("got %s, %d ch, %d frames; want WAV, 2 ch, 4410 frames", f.Info.Format, f.Info.Channels, f.Buffer.Frames())
	}

	cur, ok := s.Current()
	if !ok || cur.Path != path || cur.Buffer != f.Buffer {
		t.Errorf("Current() = %q, %v; want the file just opened", cur.Path, ok)
	}
}

func TestOpenReplacesPreviousFile(t *testing.T) {
	first, _ := writeWAV(t, "first.wav", 1)
	second, _ := writeWAV(t, "second.wav", 2)
	var s session.Session

	if _, err := s.Open(first); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(second); err != nil {
		t.Fatal(err)
	}
	if cur, _ := s.Current(); cur.Path != second {
		t.Errorf("Current().Path = %q, want %q", cur.Path, second)
	}
}

// A failed open (e.g. dropping a text file by mistake) must not throw away
// the file the user is working on.
func TestFailedOpenKeepsCurrentFile(t *testing.T) {
	good, _ := writeWAV(t, "good.wav", 1)
	bad := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(bad, []byte("not audio at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	var s session.Session
	if _, err := s.Open(good); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Open(bad); !errors.Is(err, decode.ErrUnsupported) {
		t.Errorf("Open(text file) error = %v, want ErrUnsupported", err)
	}
	if _, err := s.Open(filepath.Join(t.TempDir(), "missing.wav")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open(missing) error = %v, want fs.ErrNotExist", err)
	}
	if cur, ok := s.Current(); !ok || cur.Path != good {
		t.Errorf("Current() = %q, %v; want %q still open", cur.Path, ok, good)
	}
}

// Wails runs every bound method in its own goroutine, so Open and Current
// can run at the same time. This test exercises that; run it with -race
// (needs cgo) to let the race detector check the locking too.
func TestConcurrentUse(t *testing.T) {
	path, _ := writeWAV(t, "tone.wav", 2)
	var s session.Session
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := s.Open(path); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if f, ok := s.Current(); ok && f.Buffer == nil {
				t.Error("Current() returned a file without a buffer")
			}
		}()
	}
	wg.Wait()
}

func TestOpenBuildsPeaks(t *testing.T) {
	path, _ := writeWAV(t, "tone.wav", 2)
	var s session.Session
	f, err := s.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Peaks == nil {
		t.Fatal("File.Peaks is nil after Open")
	}
	if f.Peaks.Frames() != f.Buffer.Frames() || f.Peaks.Channels() != 2 {
		t.Errorf("Peaks has %d frames / %d ch, want %d / 2", f.Peaks.Frames(), f.Peaks.Channels(), f.Buffer.Frames())
	}
	// The tone peaks at about ±0.5 (written as 16-bit, so not exactly).
	mm := f.Peaks.Range(0, 0, f.Buffer.Frames())
	if mm.Max < 0.49 || mm.Max > 0.51 || mm.Min > -0.49 || mm.Min < -0.51 {
		t.Errorf("whole-file peak = %+v, want about ±0.5", mm)
	}
}
