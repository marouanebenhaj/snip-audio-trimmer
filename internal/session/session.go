// Package session holds the audio file that is currently open in Snip.
//
// Later features (waveform, playback, export) read the open file from
// here. The session never talks to Wails, so it is tested with plain
// go test.
package session

import (
	"os"
	"sync"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/dsp"
)

// File is an opened audio file: where it came from and its decoded audio.
type File struct {
	Path   string
	Size   int64 // bytes on disk
	Info   decode.Info
	Buffer *audio.Buffer
	Peaks  *dsp.Peaks // min/max pyramid over Buffer, for the waveform
}

// Session is the currently open file. The zero value is an empty session,
// ready to use. It is safe for concurrent use.
type Session struct {
	mu   sync.RWMutex
	file *File
}

// Open decodes the file at path and makes it the current file. If decoding
// fails, the current file is kept and the error is returned unchanged, so
// callers can test it with errors.Is (decode.ErrUnsupported,
// decode.ErrCorrupt, fs.ErrNotExist, ...).
func (s *Session) Open(path string) (File, error) {
	buf, info, err := decode.Open(path)
	if err != nil {
		return File{}, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return File{}, err
	}

	// Build the waveform pyramid before taking the lock: requests for the
	// previous file aren't blocked meanwhile. Peaks never changes after
	// this, so readers need no lock.
	f := &File{Path: path, Size: st.Size(), Info: info, Buffer: buf, Peaks: dsp.BuildPeaks(buf)}
	s.mu.Lock()
	s.file = f
	s.mu.Unlock()
	return *f, nil
}

// Current returns the open file, and false if no file is open.
func (s *Session) Current() (File, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.file == nil {
		return File{}, false
	}
	return *s.file, true
}
