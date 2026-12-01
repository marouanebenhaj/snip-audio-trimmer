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
- [ ] Step 2 — first commit + public GitHub repo
- [ ] Step 3 — research report + architecture + feature plan (to be saved here as a checklist)
- [ ] Step 4 — features (checklist added after Step 3 approval)
