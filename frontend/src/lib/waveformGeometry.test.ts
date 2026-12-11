import { describe, expect, it } from 'vitest'
import { columnFrames, columnXs, columnY, lanes, selectionXs, type Peaks } from './waveformGeometry'

const peaks = (start: number, end: number, columns: number): Peaks => ({
  start,
  end,
  columns,
  channels: [new Array<number>(2 * columns).fill(0)],
})

describe('columnFrames', () => {
  it('splits the range like Go does: no gaps, uneven when it must be', () => {
    const p = peaks(100, 110, 4) // 10 frames in 4 columns: 2, 3, 2, 3
    expect([0, 1, 2, 3].map((i) => columnFrames(p, i))).toEqual([
      [100, 102],
      [102, 105],
      [105, 107],
      [107, 110],
    ])
  })
})

describe('columnXs', () => {
  it('places columns by their frames', () => {
    // 1000 frames in 100 columns, view from frame 0 at 10 frames per CSS px, dpr 1.
    const xs = columnXs(peaks(0, 1000, 100), { start: 0, framesPerPx: 10 }, 1, 1000)
    expect(xs[0]).toEqual({ x: 0, w: 1 })
    expect(xs[99]).toEqual({ x: 99, w: 1 })
  })
  it('uses device pixels', () => {
    const xs = columnXs(peaks(0, 1000, 100), { start: 0, framesPerPx: 10 }, 2, 2000)
    expect(xs[1]).toEqual({ x: 2, w: 2 })
  })
  it('redraws old peaks at the new position after a scroll', () => {
    // Peaks fetched for frames 0–1000; the view has since scrolled 50 px right.
    const xs = columnXs(peaks(0, 1000, 100), { start: 500, framesPerPx: 10 }, 1, 1000)
    expect(xs[60]).toEqual({ x: 10, w: 1 })
    expect(xs[10]).toBeNull() // now left of the canvas
  })
  it('keeps every visible column at least 1 pixel wide', () => {
    const xs = columnXs(peaks(0, 1000, 1000), { start: 0, framesPerPx: 100 }, 1, 1000)
    expect(xs.every((c) => c === null || c.w >= 1)).toBe(true)
  })
})

describe('lanes', () => {
  it('stacks one lane per channel with a gap', () => {
    expect(lanes(24, 201, 2, 1)).toEqual([
      { top: 24, height: 100, mid: 74 },
      { top: 125, height: 100, mid: 175 },
    ])
  })
  it('gives a mono file the whole height', () => {
    expect(lanes(0, 300, 1, 1)).toEqual([{ top: 0, height: 300, mid: 150 }])
  })
})

describe('columnY', () => {
  const lane = { top: 0, height: 108, mid: 54 } // 50 px per half after a 4-px pad
  it('draws full scale from the top pad to the bottom pad', () => {
    expect(columnY(lane, -127, 127, 4)).toEqual({ y: 4, h: 101 })
  })
  it('draws silence as a 1-pixel line on the zero line', () => {
    expect(columnY(lane, 0, 0, 4)).toEqual({ y: 54, h: 1 })
  })
  it('draws a positive-only column above the zero line', () => {
    expect(columnY(lane, 0, 127, 4)).toEqual({ y: 4, h: 51 })
  })
})

describe('selectionXs', () => {
  // 10 frames per CSS px from frame 1000, at 150 %: device x = (frame − 1000) / 10 × 1.5
  const v = { start: 1000, framesPerPx: 10 }
  it('maps a visible selection to device pixels', () => {
    expect(selectionXs({ start: 2000, end: 3000 }, v, 1.5, 600)).toEqual({ x0: 150, x1: 300 })
  })
  it('clips a selection that runs off either side', () => {
    expect(selectionXs({ start: 0, end: 3000 }, v, 1.5, 600)).toEqual({ x0: 0, x1: 300 })
    expect(selectionXs({ start: 2000, end: 9000 }, v, 1.5, 600)).toEqual({ x0: 150, x1: 600 })
    expect(selectionXs({ start: 0, end: 9000 }, v, 1.5, 600)).toEqual({ x0: 0, x1: 600 })
  })
  it('returns null when entirely off screen', () => {
    expect(selectionXs({ start: 0, end: 900 }, v, 1.5, 600)).toBeNull()
    expect(selectionXs({ start: 0, end: 1000 }, v, 1.5, 600)).toBeNull() // ends exactly at the left edge
    expect(selectionXs({ start: 5000, end: 6000 }, v, 1.5, 600)).toBeNull() // starts at x = 600
  })
  it('is at least 1 px wide', () => {
    expect(selectionXs({ start: 2000, end: 2001 }, v, 1.5, 600)).toEqual({ x0: 150, x1: 151 })
  })
})
