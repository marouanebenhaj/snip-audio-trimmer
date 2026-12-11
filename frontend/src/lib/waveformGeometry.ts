// Where things go on the waveform canvas, in device pixels. Pure
// functions (tested in waveformGeometry.test.ts); drawWaveform.ts only
// paints what these return.

import type { Selection } from './selection'
import type { View } from './view'

/** What Go's Waveform binding returns (see WaveformData in app.go). */
export interface Peaks {
  start: number
  end: number
  columns: number
  /** Per channel: min0, max0, min1, max1, … as -127…127. */
  channels: number[][]
}

/**
 * The frames [from, to) that column i covers, with the same integer
 * formula as Peaks.Columns in Go (internal/audio/dsp/peaks.go):
 * from = start + ⌊i·span/n⌋. Using the exact same split means each column
 * is drawn over exactly the frames it summarises, even when columns are
 * uneven (span not a multiple of n).
 */
export function columnFrames(p: Peaks, i: number): [from: number, to: number] {
  const span = p.end - p.start
  return [p.start + Math.floor((i * span) / p.columns), p.start + Math.floor(((i + 1) * span) / p.columns)]
}

/** A column's horizontal extent on the canvas, in device pixels. */
export interface ColumnX {
  x: number
  w: number
}

/**
 * Maps every column to device pixels for the current view. The peaks may
 * be for an older view (the answer to the newest request hasn't arrived
 * yet): because columns are placed by their frames, old peaks are simply
 * drawn at their new position, so scrolling and zooming react instantly
 * and sharpen when the new peaks arrive.
 *
 * Every column is at least 1 device pixel wide. Columns entirely off
 * screen are skipped (returned as null).
 */
export function columnXs(p: Peaks, v: View, dpr: number, canvasWidth: number): (ColumnX | null)[] {
  const out: (ColumnX | null)[] = []
  for (let i = 0; i < p.columns; i++) {
    const [from, to] = columnFrames(p, i)
    const x0 = Math.round(((from - v.start) / v.framesPerPx) * dpr)
    const x1 = Math.round(((to - v.start) / v.framesPerPx) * dpr)
    const w = Math.max(1, x1 - x0)
    out.push(x0 + w <= 0 || x0 >= canvasWidth ? null : { x: x0, w })
  }
  return out
}

/** One channel's horizontal strip of the canvas. */
export interface Lane {
  top: number
  height: number
  /** The y of the zero line. */
  mid: number
}

/**
 * Splits the area below the ruler into one lane per channel, separated by
 * `gap` device pixels. All values are whole pixels (crisp lines).
 */
export function lanes(top: number, height: number, channels: number, gap: number): Lane[] {
  const each = Math.floor((height - gap * (channels - 1)) / channels)
  return Array.from({ length: channels }, (_, ch) => {
    const t = top + ch * (each + gap)
    return { top: t, height: each, mid: t + Math.floor(each / 2) }
  })
}

/**
 * The vertical extent of one column: from its max (top) to its min
 * (bottom), with `pad` device pixels kept free above and below. At least
 * 1 pixel tall, so silence still draws a thin line.
 */
export function columnY(lane: Lane, min: number, max: number, pad: number): { y: number; h: number } {
  const scale = (lane.height / 2 - pad) / 127
  const y = Math.round(lane.mid - max * scale)
  const bottom = Math.round(lane.mid - min * scale)
  return { y, h: Math.max(1, bottom - y + 1) }
}

/**
 * A selection [start, end) in device pixels, clipped to the canvas; null
 * if it's entirely off screen. At least 1 px wide, so a tiny selection
 * zoomed out stays visible.
 */
export function selectionXs(sel: Selection, v: View, dpr: number, canvasWidth: number): { x0: number; x1: number } | null {
  const a = Math.round(((sel.start - v.start) / v.framesPerPx) * dpr)
  const b = Math.max(a + 1, Math.round(((sel.end - v.start) / v.framesPerPx) * dpr))
  if (b <= 0 || a >= canvasWidth) return null
  return { x0: Math.max(0, a), x1: Math.min(canvasWidth, b) }
}
