package decode_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio"
	"github.com/marouanebenhaj/snip-audio-trimmer/internal/audio/decode"
)

// WAV format codes used in the fmt chunk.
const (
	codePCM        = 1
	codeADPCM      = 2
	codeFloat      = 3
	codeMuLaw      = 7
	codeExtensible = 0xFFFE
)

// chunk is one RIFF chunk. size is the size written in the header; it is
// normally len(data), but tests can lie about it to simulate broken files.
type chunk struct {
	id   string
	size uint32
	data []byte
}

func newChunk(id string, data []byte) chunk {
	return chunk{id: id, size: uint32(len(data)), data: data}
}

// riff builds a complete WAV file: the 12-byte RIFF/WAVE header followed by
// the chunks, each with its 8-byte header and a padding byte if odd-sized.
func riff(chunks ...chunk) []byte {
	var body []byte
	body = append(body, "WAVE"...)
	for _, c := range chunks {
		body = append(body, c.id...)
		body = binary.LittleEndian.AppendUint32(body, c.size)
		body = append(body, c.data...)
		if len(c.data)%2 == 1 {
			body = append(body, 0)
		}
	}
	out := append([]byte("RIFF"), binary.LittleEndian.AppendUint32(nil, uint32(len(body)))...)
	return append(out, body...)
}

// rawFmt builds a 16-byte fmt chunk with every field given explicitly.
func rawFmt(code, channels, rate, blockAlign, bits int) chunk {
	var b []byte
	b = binary.LittleEndian.AppendUint16(b, uint16(code))
	b = binary.LittleEndian.AppendUint16(b, uint16(channels))
	b = binary.LittleEndian.AppendUint32(b, uint32(rate))
	b = binary.LittleEndian.AppendUint32(b, uint32(rate*blockAlign)) // byte rate
	b = binary.LittleEndian.AppendUint16(b, uint16(blockAlign))
	b = binary.LittleEndian.AppendUint16(b, uint16(bits))
	return newChunk("fmt ", b)
}

// fmtChunk builds a correct 16-byte fmt chunk.
func fmtChunk(code, channels, rate, bits int) chunk {
	return rawFmt(code, channels, rate, channels*bits/8, bits)
}

// extFmt builds a 40-byte WAVE_FORMAT_EXTENSIBLE fmt chunk whose sub-format
// GUID starts with subCode (1 = PCM, 3 = float).
func extFmt(subCode, channels, rate, bits int) chunk {
	c := rawFmt(codeExtensible, channels, rate, channels*bits/8, bits)
	b := c.data
	b = binary.LittleEndian.AppendUint16(b, 22)           // size of the extension
	b = binary.LittleEndian.AppendUint16(b, uint16(bits)) // valid bits per sample
	b = binary.LittleEndian.AppendUint32(b, 0)            // channel mask
	b = binary.LittleEndian.AppendUint16(b, uint16(subCode))
	b = append(b, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71)
	return newChunk("fmt ", b)
}

func pcm16(v ...int16) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint16(b, uint16(x))
	}
	return b
}

func pcm32(v ...int32) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, uint32(x))
	}
	return b
}

func float32s(v ...float32) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
	}
	return b
}

func float64s(v ...float64) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(x))
	}
	return b
}

// encode16 turns float samples into 16-bit PCM with rounding and clipping,
// like a real WAV writer would.
func encode16(samples []float32) []byte {
	var b []byte
	for _, s := range samples {
		v := math.Round(float64(s) * 32768)
		v = max(-32768, min(32767, v))
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(v)))
	}
	return b
}

// mustDecode decodes data and stops the test on an error or a nil buffer,
// so a stub that returns nil fails cleanly instead of panicking.
func mustDecode(t *testing.T, data []byte) (*audio.Buffer, decode.Info) {
	t.Helper()
	b, info, err := decodeBytes(data)
	if err != nil {
		t.Fatalf("DecodeWAV() error = %v, want nil", err)
	}
	if b == nil {
		t.Fatal("DecodeWAV() returned a nil buffer without an error")
	}
	return b, info
}

func closeTo(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1e-7
}
