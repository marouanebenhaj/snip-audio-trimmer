// Paints the waveform and its time ruler on a 2D canvas context. All the
// "where" comes from waveformGeometry.ts and ticks.ts (tested); this file
// only turns those numbers into fillRect / fillText calls.
//
// Everything here is in DEVICE pixels: the canvas bitmap is the CSS size
// × devicePixelRatio (see useCanvasSize), so one unit = one screen pixel
// and lines stay crisp at 125 %, 150 %, 200 % scaling.

import { formatTick, tickStep, tickTimes } from './ticks'
import type { Selection } from './selection'
import { columnXs, columnY, lanes, selectionXs, type Lane, type Peaks } from './waveformGeometry'
import { xAt, type View } from './view'

/** Colours, read from the CSS variables in style.css (one place to restyle). */
export interface Theme {
  bg: string
  lane: string
  zero: string
  wave: string
  rulerText: string
  tick: string
  selection: string
  font: string
}

export function readTheme(el: Element): Theme {
  const css = getComputedStyle(el)
  const v = (name: string) => css.getPropertyValue(name).trim()
  return {
    bg: v('--bg'),
    lane: v('--surface'),
    zero: v('--border-strong'),
    wave: v('--accent'),
    rulerText: v('--muted'),
    tick: v('--border-strong'),
    selection: v('--selection'),
    font: v('--font'),
  }
}

/** Sizes in CSS pixels; multiplied by dpr when drawing. */
export const RULER_HEIGHT = 24
export const LANE_GAP = 1
export const LANE_PAD = 4
/** The grab tabs at the top of the selection edges (main view only). */
export const HANDLE_WIDTH = 8
export const HANDLE_HEIGHT = 12

export interface WaveformScene {
  /** Canvas bitmap size (device pixels). */
  width: number
  height: number
  dpr: number
  view: View
  /** The newest peaks received, possibly for an older view; null before the first. */
  peaks: Peaks | null
  channels: number
  frames: number
  sampleRate: number
  /** Draw the time ruler on top (the main view) or not (the overview). */
  ruler: boolean
  /** Drawn over the waveform; handles too when ruler is on. */
  selection: Selection | null
  theme: Theme
}

export function drawWaveform(ctx: CanvasRenderingContext2D, s: WaveformScene) {
  const { width, height, dpr, view, theme } = s
  ctx.fillStyle = theme.bg
  ctx.fillRect(0, 0, width, height)

  const rulerH = s.ruler ? Math.round(RULER_HEIGHT * dpr) : 0
  if (s.ruler) drawRuler(ctx, s, rulerH)

  // Lanes stop where the file ends (a short file at max zoom-in, or the
  // last screen of a scrolled view), so "no audio" looks different from silence.
  const fileEndX = Math.min(width, Math.round(xAt(view, s.frames) * dpr))
  const fileStartX = Math.max(0, Math.round(xAt(view, 0) * dpr))
  const laneList = lanes(rulerH, height - rulerH, s.channels, Math.max(1, Math.round(LANE_GAP * dpr)))
  for (const lane of laneList) {
    ctx.fillStyle = theme.lane
    ctx.fillRect(fileStartX, lane.top, fileEndX - fileStartX, lane.height)
    ctx.fillStyle = theme.zero
    ctx.fillRect(fileStartX, lane.mid, fileEndX - fileStartX, 1)
  }
  if (s.peaks) drawPeaks(ctx, s, s.peaks, laneList)
  if (s.selection) drawSelection(ctx, s, s.selection, rulerH)
}

function drawPeaks(ctx: CanvasRenderingContext2D, s: WaveformScene, peaks: Peaks, laneList: Lane[]) {
  const { width, dpr, view, theme } = s
  // One rectangle per column and channel, from max down to min. Setting
  // fillStyle once and issuing plain fillRects is the fastest way to draw
  // thousands of bars on a 2D canvas.
  const xs = columnXs(peaks, view, dpr, width)
  const pad = Math.round(LANE_PAD * dpr)
  ctx.fillStyle = theme.wave
  peaks.channels.forEach((values, ch) => {
    const lane = laneList[ch]
    if (!lane) return
    xs.forEach((col, i) => {
      if (!col) return
      const { y, h } = columnY(lane, values[2 * i], values[2 * i + 1], pad)
      ctx.fillRect(col.x, y, col.w, h)
    })
  })
}

/**
 * The selection: a translucent tint over the lanes (the waveform shows
 * through), 1-px edges over the full height, and grab tabs in the ruler
 * on the inside of each edge. Edges and tabs only where they're on screen.
 */
function drawSelection(ctx: CanvasRenderingContext2D, s: WaveformScene, sel: Selection, rulerH: number) {
  const { width, height, dpr, view, theme } = s
  const xs = selectionXs(sel, view, dpr, width)
  if (!xs) return
  ctx.fillStyle = theme.selection
  ctx.fillRect(xs.x0, rulerH, xs.x1 - xs.x0, height - rulerH)

  const line = Math.max(1, Math.round(dpr))
  const hw = Math.round(HANDLE_WIDTH * dpr)
  const hh = Math.round(HANDLE_HEIGHT * dpr)
  ctx.fillStyle = theme.wave
  const startX = Math.round(xAt(view, sel.start) * dpr)
  const endX = Math.round(xAt(view, sel.end) * dpr)
  if (startX >= 0 && startX < width) {
    ctx.fillRect(startX, 0, line, height)
    if (s.ruler) ctx.fillRect(startX, 0, hw, hh)
  }
  if (endX > 0 && endX <= width) {
    ctx.fillRect(endX - line, 0, line, height)
    if (s.ruler) ctx.fillRect(endX - hw, 0, hw, hh)
  }
}

function drawRuler(ctx: CanvasRenderingContext2D, s: WaveformScene, rulerH: number) {
  const { dpr, view, theme, sampleRate } = s
  const cssWidth = s.width / dpr
  const step = tickStep(view.framesPerPx / sampleRate)
  const from = view.start / sampleRate
  const to = (view.start + cssWidth * view.framesPerPx) / sampleRate

  ctx.fillStyle = theme.tick
  ctx.fillRect(0, rulerH - 1, s.width, 1) // baseline under the ruler

  ctx.font = `${Math.round(11 * dpr)}px ${theme.font}`
  ctx.textBaseline = 'middle'
  const tickH = Math.round(6 * dpr)
  for (const t of tickTimes(from, to, step)) {
    const x = Math.round(xAt(view, t * sampleRate) * dpr)
    ctx.fillStyle = theme.tick
    ctx.fillRect(x, rulerH - tickH, Math.max(1, Math.round(dpr)), tickH)
    ctx.fillStyle = theme.rulerText
    ctx.fillText(formatTick(t, step), x + Math.round(4 * dpr), Math.round((rulerH - tickH) / 2))
  }
}
