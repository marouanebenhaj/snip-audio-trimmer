// The waveform's view: which part of the file is on screen, and how zoomed.
// Pure functions, no React and no canvas, so they are unit-tested in
// view.test.ts. Selection (Feature 4) and the playhead (Feature 5) use the
// same frame ↔ x mapping.
//
// Units: frames (sample positions, one per channel) and CSS pixels. The
// canvas works in device pixels; multiply by devicePixelRatio there.

export interface View {
  /** The frame at the left edge. Not rounded: smooth scrolling needs fractions. */
  start: number
  /** How many frames one CSS pixel covers. Bigger = zoomed out. */
  framesPerPx: number
}

/** The space the view lives in: the file and the canvas. */
export interface Viewport {
  /** Frames in the file. */
  frames: number
  /** Canvas width in CSS pixels. */
  width: number
  /** window.devicePixelRatio (1 at 100 % scaling, 1.5 at 150 %, …). */
  dpr: number
}

/** Zooming in stops at one frame per device pixel (decision 3 of Feature 3). */
export function minFramesPerPx(vp: Viewport): number {
  return 1 / vp.dpr
}

/** Zooming out stops when the whole file fits. A file shorter than the
 * canvas at maximum zoom-in can't fill it; then both limits are equal. */
export function maxFramesPerPx(vp: Viewport): number {
  return Math.max(vp.frames / vp.width, minFramesPerPx(vp))
}

/** Brings a view back inside the limits: zoom between min and max, and
 * no scrolling before the first frame or past the last one. */
export function clampView(v: View, vp: Viewport): View {
  const framesPerPx = Math.min(Math.max(v.framesPerPx, minFramesPerPx(vp)), maxFramesPerPx(vp))
  const lastStart = Math.max(0, vp.frames - vp.width * framesPerPx)
  const start = Math.min(Math.max(v.start, 0), lastStart)
  return { start, framesPerPx }
}

/** The whole file, fitted to the width. */
export function fitView(vp: Viewport): View {
  return clampView({ start: 0, framesPerPx: maxFramesPerPx(vp) }, vp)
}

/** The frame under CSS x. */
export function frameAt(v: View, x: number): number {
  return v.start + x * v.framesPerPx
}

/** The CSS x of a frame (may be outside 0…width). */
export function xAt(v: View, frame: number): number {
  return (frame - v.start) / v.framesPerPx
}

/**
 * Zooms by factor (> 1 zooms in) while the frame under x stays under x:
 * that's what makes Ctrl + wheel feel anchored to the mouse.
 *
 *   frameAtX = start + x · framesPerPx          (before)
 *   frameAtX = start' + x · framesPerPx'        (after, same frame)
 *   → start' = frameAtX − x · framesPerPx'
 */
export function zoomAt(v: View, factor: number, x: number, vp: Viewport): View {
  const anchor = frameAt(v, x)
  const framesPerPx = clampView({ start: v.start, framesPerPx: v.framesPerPx / factor }, vp).framesPerPx
  return clampView({ start: anchor - x * framesPerPx, framesPerPx }, vp)
}

/** Scrolls by dx CSS pixels (positive = later in the file). */
export function scrollBy(v: View, dx: number, vp: Viewport): View {
  return clampView({ start: v.start + dx * v.framesPerPx, framesPerPx: v.framesPerPx }, vp)
}

/** Moves the view so that frame is in the middle (overview clicks). */
export function centerOn(v: View, frame: number, vp: Viewport): View {
  return clampView({ start: frame - (vp.width / 2) * v.framesPerPx, framesPerPx: v.framesPerPx }, vp)
}

/** The whole frames on screen, as [start, end), for a Waveform request. */
export function visibleRange(v: View, vp: Viewport): { start: number; end: number } {
  const start = Math.max(0, Math.floor(v.start))
  const end = Math.min(vp.frames, Math.ceil(v.start + vp.width * v.framesPerPx))
  return { start, end }
}

/**
 * How many frames one wheel event scrolls or how much it zooms. Wheel
 * deltas come in pixels (deltaMode 0, touchpads and most mice), lines (1)
 * or pages (2); this turns them into pixels.
 */
export function wheelPixels(delta: number, deltaMode: number, width: number): number {
  if (deltaMode === 1) return delta * 16
  if (deltaMode === 2) return delta * width
  return delta
}

/** Ctrl + wheel: one mouse notch (100 px) zooms by 2^(1/3) ≈ 1.26, three
 * notches double. Touchpad pinches send small deltas, so they zoom smoothly. */
export function wheelZoomFactor(deltaPx: number): number {
  return 2 ** (-deltaPx / 300)
}
