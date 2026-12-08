package decode

import "testing"

func TestParseFrameHeader(t *testing.T) {
	tests := []struct {
		name     string
		h        []byte
		channels int
		ok       bool
	}{
		// 0xFFFB = sync + MPEG-1 + Layer III + no CRC; 0x90 = 128 kbit/s, 44.1 kHz.
		{"MPEG-1 stereo", []byte{0xFF, 0xFB, 0x90, 0x00}, 2, true},
		{"MPEG-1 joint stereo", []byte{0xFF, 0xFB, 0x90, 0x40}, 2, true},
		{"MPEG-1 dual channel", []byte{0xFF, 0xFB, 0x90, 0x80}, 2, true},
		{"MPEG-1 mono", []byte{0xFF, 0xFB, 0x90, 0xC0}, 1, true},
		{"MPEG-2 mono", []byte{0xFF, 0xF3, 0x90, 0xC0}, 1, true},
		{"MPEG-2.5", []byte{0xFF, 0xE3, 0x90, 0x00}, 2, true},
		{"with CRC", []byte{0xFF, 0xFA, 0x90, 0x00}, 2, true},

		{"too short", []byte{0xFF, 0xFB, 0x90}, 0, false},
		{"no sync", []byte{0xFE, 0xFB, 0x90, 0x00}, 0, false},
		{"sync too short", []byte{0xFF, 0xDB, 0x90, 0x00}, 0, false},
		{"reserved version", []byte{0xFF, 0xEB, 0x90, 0x00}, 0, false},
		{"Layer II", []byte{0xFF, 0xFD, 0x90, 0x00}, 0, false},
		{"Layer I", []byte{0xFF, 0xFF, 0x90, 0x00}, 0, false},
		{"reserved layer", []byte{0xFF, 0xF9, 0x90, 0x00}, 0, false},
		{"free bitrate", []byte{0xFF, 0xFB, 0x00, 0x00}, 0, false},
		{"bad bitrate", []byte{0xFF, 0xFB, 0xF0, 0x00}, 0, false},
		{"reserved sample rate", []byte{0xFF, 0xFB, 0x9C, 0x00}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channels, ok := parseFrameHeader(tt.h)
			if channels != tt.channels || ok != tt.ok {
				t.Errorf("parseFrameHeader(% x) = %d, %v; want %d, %v", tt.h, channels, ok, tt.channels, tt.ok)
			}
		})
	}
}

func TestID3Size(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"no tag", []byte{0xFF, 0xFB, 0x90, 0x00, 0, 0, 0, 0, 0, 0}, 0},
		{"too short", []byte("ID3\x04\x00"), 0},
		{"empty tag", []byte("ID3\x04\x00\x00\x00\x00\x00\x00"), 10},
		// Syncsafe: each byte carries 7 bits. 0x01 0x00 = 1<<7 = 128.
		{"128-byte tag", []byte("ID3\x04\x00\x00\x00\x00\x01\x00"), 10 + 128},
		{"largest tag", []byte("ID3\x04\x00\x00\x7f\x7f\x7f\x7f"), 10 + 1<<28 - 1},
		{"with footer", []byte("ID3\x04\x00\x10\x00\x00\x00\x05"), 10 + 5 + 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := id3Size(tt.data); got != tt.want {
				t.Errorf("id3Size(%q) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestFindFrame(t *testing.T) {
	frame := []byte{0xFF, 0xFB, 0x90, 0xC0}
	tests := []struct {
		name     string
		data     []byte
		pos      int
		channels int
		ok       bool
	}{
		{"at start", frame, 0, 1, true},
		{"after junk", append([]byte{0, 0xFF, 0x12, 0}, frame...), 4, 1, true},
		{"none", []byte("no audio here"), 0, 0, false},
		{"beyond the search limit", append(make([]byte, maxFrameSearch), frame...), 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos, channels, ok := findFrame(tt.data)
			if pos != tt.pos || channels != tt.channels || ok != tt.ok {
				t.Errorf("findFrame() = %d, %d, %v; want %d, %d, %v", pos, channels, ok, tt.pos, tt.channels, tt.ok)
			}
		})
	}
}
