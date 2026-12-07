package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/session"
)

// App is bound to the frontend: its exported methods become JavaScript
// functions in frontend/wailsjs/go/main/App.js. It stays thin; the real
// work happens in internal/ packages that don't know about Wails.
type App struct {
	ctx     context.Context
	session session.Session
}

// NewApp creates the App.
func NewApp() *App {
	return &App{}
}

// startup is called by Wails when the app starts. The context is needed
// for runtime calls such as dialogs.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// FileInfo is what the UI shows about the open file. It deliberately has
// no samples: audio never travels to the frontend as JSON.
type FileInfo struct {
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	SizeBytes  int64   `json:"sizeBytes"`
	Format     string  `json:"format"`
	Codec      string  `json:"codec"`
	SampleRate int     `json:"sampleRate"`
	Channels   int     `json:"channels"`
	BitDepth   int     `json:"bitDepth"`
	Frames     int     `json:"frames"`
	DurationMs float64 `json:"durationMs"`
	Truncated  bool    `json:"truncated"`
}

// ChooseFile shows the Windows file picker and returns the chosen path,
// or "" if the user cancels. It doesn't open the file: the frontend then
// calls OpenPath, the same way it does for drag-and-drop.
func (a *App) ChooseFile() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open audio file",
		Filters: []runtime.FileFilter{
			{DisplayName: "WAV audio (*.wav)", Pattern: "*.wav;*.wave"},
			{DisplayName: "All files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", userError{"Couldn't show the file dialog", "Please try again.", err.Error()}
	}
	return path, nil
}

// OpenPath decodes the file at path and makes it the open file.
func (a *App) OpenPath(path string) (FileInfo, error) {
	f, err := a.session.Open(path)
	if err != nil {
		return FileInfo{}, explain(filepath.Base(path), err)
	}
	return newFileInfo(f), nil
}

func newFileInfo(f session.File) FileInfo {
	return FileInfo{
		Name:       filepath.Base(f.Path),
		Path:       f.Path,
		SizeBytes:  f.Size,
		Format:     f.Info.Format,
		Codec:      f.Info.Codec,
		SampleRate: f.Info.SampleRate,
		Channels:   f.Info.Channels,
		BitDepth:   f.Info.BitDepth,
		Frames:     f.Buffer.Frames(),
		DurationMs: float64(f.Info.Duration) / float64(time.Millisecond),
		Truncated:  f.Info.Truncated,
	}
}

// userError is an error meant to be shown to the user. Wails passes
// Error() to JavaScript as a string, so it joins the parts with newlines
// and the frontend splits them again (see frontend/src/lib/errors.ts).
type userError struct {
	Title     string // short headline, e.g. "Damaged file"
	Detail    string // one or two plain sentences
	Technical string // the original error, for bug reports
}

func (e userError) Error() string {
	return e.Title + "\n" + e.Detail + "\n" + e.Technical
}

// explain turns an error from opening name into a message for the user.
// The sentinel errors decide the wording; the original error is kept as
// the technical detail.
func explain(name string, err error) userError {
	tech := err.Error()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return userError{"File not found", fmt.Sprintf("%q no longer exists. It may have been moved or deleted.", name), tech}
	case errors.Is(err, fs.ErrPermission):
		return userError{"No permission", fmt.Sprintf("Snip isn't allowed to read %q.", name), tech}
	case errors.Is(err, decode.ErrUnsupported):
		return userError{"Unsupported file", fmt.Sprintf("Snip can't open %q. It opens WAV files (PCM 8/16/24/32-bit and 32/64-bit float).", name), tech}
	case errors.Is(err, decode.ErrCorrupt):
		return userError{"Damaged file", fmt.Sprintf("%q looks like a WAV file, but it is damaged and can't be read.", name), tech}
	default:
		return userError{"Couldn't open file", fmt.Sprintf("Something went wrong while reading %q.", name), tech}
	}
}
