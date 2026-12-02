# Snip — Research & Plan (approved 2026-12-02)

Library data checked on 2026-12-01 (Go module proxy + GitHub API).

---

## 1. Decoding (pure Go)

| Format | Option | State | License | Verdict |
|---|---|---|---|---|
| WAV | `github.com/go-audio/wav` v1.1.0 | **Archived**, last release 2022 | Apache-2.0 | Works, but an archived dependency in a new project reads poorly |
| WAV | `github.com/youpy/go-wav` v0.3.2 | Inactive since 2022 | BSD-2 | Same problem |
| WAV | **Own reader/writer** | — | MIT (ours) | ✅ **Recommended.** RIFF = chunks of `[4-byte ID][4-byte size][data]`. PCM 8/16/24/32, float 32/64, `WAVE_FORMAT_EXTENSIBLE` ≈ 250 lines. Great candidate for Marouane to code. |
| MP3 | `github.com/hajimehoshi/go-mp3` v0.3.4 | **Archived**, but still a dependency of Ebitengine (battle-tested) | Apache-2.0 | ✅ **Use, pinned, behind our own interface.** Always outputs 16-bit stereo (detect true mono by parsing the first frame header); no gapless trimming (~1,100 samples of encoder delay/padding). |
| FLAC | `github.com/mewkiz/flac` v1.0.14 | **Active** (Aug 2026, parsing hardened against corrupt files) | Unlicense | ✅ **Use.** 8–32-bit, seeking, MD5. |

## 2. Encoding

- **WAV:** own writer — 16/24-bit PCM (+ 32-bit float). Round + clip, so round-trip is exact within ±1 LSB. Optional TPDF dither for 16-bit (off by default).
- **FLAC:** `mewkiz/flac` has a usable encoder (`flac.NewEncoder`; LPC since v1.0.10, fixed prediction since v1.0.13). Low-level: we build frames ourselves. Plan: per block, try fixed-predictor orders 0–4 and keep the smallest. Slightly bigger than `flac -5`, but valid and lossless, proven by round-trip tests. ✅ No ffmpeg needed.
- **MP3:**

| | (a) ffmpeg on PATH | (b) bundled ffmpeg | (c) LAME via cgo | (d) `braheezy/shine-mp3` (pure Go) |
|---|---|---|---|---|
| Release size | +0 | +80–130 MB | +~1 MB | +~0.5 MB |
| Build complexity | none | CI download, notices, source offer | CGO + MinGW in CI; breaks `CGO_ENABLED=0` | none |
| Quality | LAME (best) | LAME | LAME | Shine: CBR only, clearly below LAME |
| License impact | none (not distributed) | GPL/LGPL obligations | LGPL (OK for open source, more to document) | LGPL-2.0; young project (27★) |
| UX | MP3 disabled until ffmpeg is installed | works out of the box | works | works |

✅ **Recommended: (a).** `exec.LookPath("ffmpeg")` and check for the `libmp3lame` encoder; pipe raw float PCM to stdin (`-f f32le -ar <rate> -ac <ch> -i pipe:0 -c:a libmp3lame -b:a 192k`); progress from bytes written. When missing: MP3 option greyed out — "MP3 export needs ffmpeg: `winget install Gyan.FFmpeg`, then restart Snip."
Gotcha: hide the console window in a GUI app with `SysProcAttr{HideWindow: true, CreationFlags: CREATE_NO_WINDOW}`. Shine = possible V2 fallback.

## 3. Playback without sending PCM through JSON

| | AssetServer → `<audio>` | AssetServer → Web Audio `AudioBuffer` | **Native Go with `ebitengine/oto/v3`** |
|---|---|---|---|
| How | `AssetServer.Handler` serves `/audio/current.wav` | `fetch` → `decodeAudioData` | Go writes samples from our Buffer to WASAPI |
| 1-hour file | OK if Range/seek works (**not verified** in Wails' Windows AssetServer — needs a prototype) | ❌ ~1 GB extra in the WebView (fetched file + decoded 48 kHz float32 copy) | ✅ zero copies |
| Loop/selection accuracy | Poor (±20–250 ms) | Sample-exact | **Sample-exact** |
| Testable in Go | no | no | ✅ position/selection/loop reader is a pure `io.Reader` |
| Costs | — | — | One oto context per process, fixed rate → open at 48 kHz and resample **for playback only**. Playhead via Go events (~30/s) + `requestAnimationFrame` interpolation + latency compensation. |
| License / cgo | — | — | Apache-2.0, active (v3.5.1, Sep 2026), no cgo on Windows |

✅ **Recommended: native oto.** Only option both sample-accurate and memory-safe for 1-hour files; also a first step into WASAPI before V1.1 recording.
The AssetServer handler is still used for **binary payloads** (spectrogram as `Uint8` via `fetch` → `ArrayBuffer`, no JSON/base64).

## 4. Native drag-and-drop (Wails v2.17)

- Go (`main.go`): `DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true}`
- JS: `OnFileDrop((x, y, paths) => …, true)` → real Windows paths. With `useDropTarget = true`, only elements with `--wails-drop-target: drop` accept drops; Wails adds `wails-drop-target-active` on hover.
- Frontend then calls the same Go `OpenFile(path)` as the Open button (after `runtime.OpenFileDialog`) — one code path.

---

## 5. Architecture

```
main.go                      Wails options (window, DnD, AssetServer handler, Bind)
app.go                       thin layer: UI calls → session/packages; progress → runtime events
internal/
  audio/                     Buffer{Samples []float32 (interleaved), SampleRate, Channels}
                             + Frames(), Duration(), Slice(start, end)
  audio/testsignal/          Sine, MultiTone, Silence, Noise — test audio generated in code
  audio/decode/              Open(path): sniff magic bytes (RIFF / fLaC / ID3 / MP3 sync)
                             wav.go (ours), mp3.go (go-mp3), flac.go (mewkiz); sentinel errors
  audio/dsp/                 peaks (multi-resolution min/max pyramid), stft (Hann + gonum FFT, dB),
                             fade, normalize, resample (playback only)
  audio/encode/              wav.go, flac.go, mp3_ffmpeg.go; common options + progress
  playback/                  oto player; pure, tested position/loop reader
  session/                   the open document: Buffer, Info, selection, cached peaks/spectrogram, mutex
  record/                    (V1.1) WASAPI loopback → *audio.Buffer → session.Load()
frontend/src/                React components, canvas renderers, hooks for bindings/events
```

Rules:
- `internal/...` never imports Wails → everything testable with plain `go test`.
- No full PCM over JSON: visible-range peaks (~2 values/pixel) via bindings; spectrogram as binary via AssetServer; audio plays natively in Go.
- Long work (decode, spectrogram, export) runs in goroutines with `context.Context` (cancellation) and `progress func(done, total int)`; `app.go` throttles to ~20 events/s via `runtime.EventsEmit`.
- Recording-ready: decoders and the future recorder both return `*audio.Buffer`; `session.Load(buf, info)` doesn't care about the source.
- Memory: float32 interleaved ≈ 635 MB per hour at 44.1 kHz stereo (≈ 690 MB at 48 kHz). Accepted for V1; int16 storage / disk streaming are V2 ideas.

## 6. Feature order

| # | Feature | Why here |
|---|---|---|
| 0 | Foundations + minimal CI (`audio.Buffer`, `testsignal`, Actions: test/vet/lint/type-check on push) | Every test needs these; CI catches regressions from day one. Release workflow stays at the end. |
| 1 | Open WAV: own decoder, Open button + drag-and-drop, file info, error messages | First real Buffer; teaches PCM and RIFF |
| 2 | MP3 + FLAC decoding behind the same `Open()`, sniffing, corrupt-file handling | Interfaces and wrapped errors |
| 3 | Waveform: peak pyramid, canvas, zoom/scroll, high-DPI | Main view; selection and playback draw on it |
| 4 | Selection: drag, handles, exact `mm:ss.mmm` inputs | Needed by play-selection and export |
| 5 | Playback: oto, play/pause, play selection, loop, playhead, click to seek | Needs selection; goroutines and channels |
| 6 | Export WAV / FLAC / MP3 with options, progress, cancel | Snip becomes a complete working trimmer (MVP) |
| 7 | Fade in/out + normalize | Plugs into export pipeline and playback preview |
| 8 | Spectrogram: own STFT, Hann, 512–4096, 50/75% overlap, dB, lin/log axis, hover readout | Technical showcase on a stable base |
| 9 | Keyboard shortcuts + help overlay | Once all actions exist |
| 10 | Polish, release workflow, README, final backend review → v1.0.0 | |
| V1.1 | WASAPI loopback recording | Only after v1.0.0 is released |

## 7. Decisions (approved 2026-12-02)

1. **Playback:** native Go with `ebitengine/oto/v3`.
2. **WAV codec:** own reader/writer.
3. **Fade/normalize:** non-destructive parameters, applied on the fly in playback and export.
4. **Order:** minimal CI at Feature 0; export before fades and spectrogram.
