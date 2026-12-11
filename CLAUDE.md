# Snip — Audio Trimmer (portfolio project)

## Goal
A polished Windows desktop audio trimmer: open WAV/MP3/FLAC, waveform + spectrogram,
selection, playback, fades/normalize, export WAV/FLAC/MP3. Portfolio project for
Marouane Ben Haj Hassine — recruiters read the code, README and release, so everything
must be clean, tested and idiomatic.

- Repo: github.com/marouanebenhaj/snip-audio-trimmer (public)
- Go module: `github.com/marouanebenhaj/snip-audio-trimmer`
- Stack: Go 1.27, Wails v2.17.1, React 19, TypeScript 5, Vite 7. Windows only.

## Roles
- Claude = mentor + pair-programmer. Explains concepts and libraries as they come up
  (Go errors, interfaces, goroutines/channels, slices, packages, testing; audio/DSP basics).
- Marouane may write parts of the Go backend. Claude builds the frontend.

## Workflow per feature (do not skip steps)
A. Explain first: what + how (concepts simply), plan (files, functions, frontend use),
   libraries (what they do, 3–5 key funcs/types, tiny example, pkg.go.dev link), reading.
B. Ask: "Do you want to code the backend for this feature?"
   - YES: Claude writes the tests first and explains them; gives steps in small chunks
     (paths, signatures, behavior). Claude does NOT write/edit Marouane's Go files while
     he works. Hints in levels: (1) nudge, (2) approach, (3) pseudo-code; full solution
     only on request. On "check": run tests, review (bugs → idiomatic Go → perf/style),
     explain each issue, then ask: fix yourself or let Claude apply (and show the diff).
   - NO: Claude implements backend + tests, then gives a short walkthrough.
C. Claude builds the frontend.
D. Run all tests/checks; show result (screenshot/description of UI).
E. Commit + push only after Marouane's OK. Commit message says when he coded the backend.
F. Update the checklist below + 3-line recap (built / learned / next).
G. Wait for OK before the next feature.

## Quality rules
- `go test ./...` and `go vet ./...` pass; frontend lint + type-check pass.
- STFT tests: sine peaks in the correct bin; silence = floor; two tones = two peaks;
  Hann window matches known values.
- Export tests: exported WAV/FLAC selection decodes back to same samples (within rounding);
  fades start/end at zero; normalize hits the target peak.
- Clear errors for broken/unsupported files; the app never crashes (no panics reach the UI).
- Never send full PCM through Wails bindings (JSON) — only peaks, downsampled spectrogram,
  and audio for playback via the AssetServer.

## General rules
- Never commit secrets or large binaries (no ffmpeg.exe). Test audio generated in code or < 1 MB.
- Only self-made or code-generated audio; no copyrighted music.
- Ask when unclear; don't guess.

## Notes / gotchas
- `main.go` embeds `frontend/dist` (`//go:embed all:frontend/dist`). `frontend/dist` is
  gitignored, so in CI the frontend must be built (or the folder created) before
  `go vet` / `go build` of the root package.
- `frontend/wailsjs/` is generated but committed (needed for frontend type-check in CI).

## Status
- [x] Step 1 — machine check (Go 1.27.4, Node 22, Wails 2.17.1, gh with `workflow` scope)
- [x] Step 2 — scaffold (react-ts template), module path set
- [x] Step 2 — first commit + public GitHub repo (https://github.com/marouanebenhaj/snip-audio-trimmer)
- [x] Step 3 — research report + architecture + feature plan approved (`plan.md`, 2026-12-02).
      Decisions: native playback with `ebitengine/oto/v3`; own WAV reader/writer; fades/normalize
      non-destructive (applied on the fly in playback + export); minimal CI at Feature 0,
      export before fades and spectrogram.
- [ ] Step 4 — features
  - [x] 0 — Foundations + minimal CI (`audio.Buffer`, `testsignal`, Actions: test/vet/lint/type-check)
        (2026-12-07; Buffer, newBuffer validation and MultiTone coded by Marouane)
  - [x] 1 — Open WAV: own decoder, Open button + drag-and-drop, file info, error messages
        (2026-12-07; WAV decoder + Open() coded by Marouane; truncated data loads with a warning)
  - [x] 2 — MP3 + FLAC decoding behind the same `Open()`, sniffing, corrupt-file handling
        (2026-12-08; MP3 + FLAC decoders and sniffing coded by Marouane; damaged/cut-off files load
        with a warning; known limits: ID3-prefixed FLAC, 32-bit FLAC, MP3 encoder delay)
  - [x] 3 — Waveform: peak pyramid, canvas, zoom/scroll, high-DPI
        (2026-12-08; Peaks stubs by Marouane, backend + frontend by Claude at his request; int8 peaks
        over JSON, one column per device px, Ctrl+wheel zoom at mouse, overview strip)
  - [x] 4 — Selection: drag, handles, exact `mm:ss.mmm` inputs
        (2026-12-11; backend + frontend by Claude at his request; selection lives in the frontend in
        frames [start, end); optional snap to zero crossings via Go `SnapToZeroCrossing`, 50 ms cap)
  - [ ] 5 — Playback: oto, play/pause, play selection, loop, playhead, click to seek
  - [ ] 6 — Export WAV / FLAC / MP3 (ffmpeg on PATH) with options, progress, cancel (MVP)
  - [ ] 7 — Fade in/out + normalize
  - [ ] 8 — Spectrogram: own STFT, Hann, 512–4096, 50/75% overlap, dB, lin/log axis, hover readout
  - [ ] 9 — Keyboard shortcuts + help overlay
  - [ ] 10 — Polish, release workflow, README, final backend review → v1.0.0
  - [ ] V1.1 — WASAPI loopback recording (only after v1.0.0)
