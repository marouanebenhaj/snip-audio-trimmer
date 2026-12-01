# Snip — Audio Trimmer for Windows

> 🚧 Work in progress. A fast, native desktop app to trim audio files, with a waveform view and a real-time spectrogram.

Built with **Go** + **Wails v2** + **React** + **TypeScript**.

## Planned features

- Open WAV / MP3 / FLAC files (drag-and-drop or Open button)
- Zoomable waveform with precise selection
- Playback, looping and seeking
- Spectrogram (custom STFT implementation)
- Fade in/out, normalize
- Export to WAV / FLAC / MP3

## Development

Requirements: Go 1.22+, Node.js 18+, [Wails CLI v2](https://wails.io/docs/gettingstarted/installation).

```powershell
wails dev     # run with hot reload
wails build   # produce build/bin/snip.exe
```

## License

[MIT](LICENSE) © Marouane Ben Haj Hassine
