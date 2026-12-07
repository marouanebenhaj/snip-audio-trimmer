package decode

import "time"

// Info describes a decoded file for display.
type Info struct {
	Format     string        // container: "WAV" (later "MP3", "FLAC")
	Codec      string        // sample encoding: "PCM" or "IEEE float"
	SampleRate int           // Hz
	Channels   int           // 1 = mono, 2 = stereo, ...
	BitDepth   int           // bits per sample as stored in the file
	Duration   time.Duration // length of the decoded audio
	Truncated  bool          // the file ended before its data chunk did
}
