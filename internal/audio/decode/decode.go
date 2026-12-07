package decode

import (
	"bufio"
	"fmt"
	"os"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
)

// Open reads the audio file at path. The format is detected from the
// file's first bytes, not from its extension.
func Open(path string) (*audio.Buffer, Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, Info{}, err
	}
	defer f.Close()

	br := bufio.NewReader(f)
	// Look at the first 12 bytes without consuming them, to detect the format.
	hdr, _ := br.Peek(12)
	switch {
	case isWAV(hdr):
		return DecodeWAV(br)
	default:
		return nil, Info{}, fmt.Errorf("%w: unknown file type", ErrUnsupported)
	}
}

// isWAV reports whether head starts with a RIFF/WAVE header.
func isWAV(head []byte) bool {
	return len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WAVE"
}
