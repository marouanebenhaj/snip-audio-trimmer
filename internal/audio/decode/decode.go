package decode

import (
	"bufio"
	"fmt"
	"io"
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
	head, _ := br.Peek(12)
	for _, ft := range formats {
		if ft.sniff(head) {
			return ft.decode(br)
		}
	}
	return nil, Info{}, fmt.Errorf("%w: unknown file type", ErrUnsupported)
}

// format ties a file format to its sniffer and its decoder.
type format struct {
	name   string
	sniff  func(head []byte) bool
	decode func(r io.Reader) (*audio.Buffer, Info, error)
}

// formats is checked in order: strong signatures first.
var formats = []format{
	{"WAV", isWAV, DecodeWAV},
	{"FLAC", isFLAC, DecodeFLAC},
	{"MP3", isMP3, DecodeMP3}, // last: weakest signature
}

// isWAV reports whether head starts with a RIFF/WAVE header.
func isWAV(head []byte) bool {
	return len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WAVE"
}

// isFLAC reports whether head starts with the FLAC stream marker.
func isFLAC(head []byte) bool {
	return len(head) >= 4 && string(head[0:4]) == "fLaC"
}

// isMP3 reports whether head starts with an ID3v2 tag or a valid
// Layer III frame header.
func isMP3(head []byte) bool {
	if id3Size(head) != 0 {
		return true
	}
	_, ok := parseFrameHeader(head)
	return ok
}
