import { describe, expect, it } from 'vitest'
import {
  centerOn,
  clampView,
  fitView,
  frameAt,
  maxFramesPerPx,
  minFramesPerPx,
  scrollBy,
  visibleRange,
  wheelPixels,
  wheelZoomFactor,
  xAt,
  zoomAt,
  type Viewport,
} from './view'

// 10 s at 48 kHz on a 1000-px canvas at 150 % scaling.
const vp: Viewport = { frames: 480_000, width: 1000, dpr: 1.5 }

describe('limits', () => {
  it('zooms in to one frame per device pixel', () => {
    expect(minFramesPerPx(vp)).toBeCloseTo(1 / 1.5)
  })
  it('zooms out until the whole file fits', () => {
    expect(maxFramesPerPx(vp)).toBe(480)
  })
  it('uses the zoom-in limit when a short file cannot fill the canvas', () => {
    expect(maxFramesPerPx({ frames: 100, width: 1000, dpr: 1 })).toBe(1)
  })
})

describe('clampView', () => {
  it('keeps a valid view unchanged', () => {
    expect(clampView({ start: 1000, framesPerPx: 10 }, vp)).toEqual({ start: 1000, framesPerPx: 10 })
  })
  it('limits the zoom', () => {
    expect(clampView({ start: 0, framesPerPx: 0.01 }, vp).framesPerPx).toBeCloseTo(1 / 1.5)
    expect(clampView({ start: 0, framesPerPx: 9999 }, vp).framesPerPx).toBe(480)
  })
  it('does not scroll before the start or past the end', () => {
    expect(clampView({ start: -500, framesPerPx: 10 }, vp).start).toBe(0)
    // 1000 px × 10 frames = 10 000 frames on screen, so the last start is 470 000.
    expect(clampView({ start: 479_000, framesPerPx: 10 }, vp).start).toBe(470_000)
  })
})

describe('fitView', () => {
  it('shows the whole file', () => {
    expect(fitView(vp)).toEqual({ start: 0, framesPerPx: 480 })
  })
})

describe('frameAt / xAt', () => {
  it('are inverses', () => {
    const v = { start: 1234.5, framesPerPx: 7.25 }
    expect(frameAt(v, 0)).toBe(1234.5)
    expect(frameAt(v, 100)).toBe(1234.5 + 725)
    expect(xAt(v, frameAt(v, 321))).toBeCloseTo(321)
  })
})

describe('zoomAt', () => {
  it('keeps the frame under the mouse in place', () => {
    const v = { start: 100_000, framesPerPx: 100 }
    const x = 250
    const before = frameAt(v, x)
    const zoomed = zoomAt(v, 2, x, vp)
    expect(zoomed.framesPerPx).toBe(50)
    expect(frameAt(zoomed, x)).toBeCloseTo(before)
  })
  it('zooms out the same way', () => {
    const v = { start: 100_000, framesPerPx: 100 }
    const zoomed = zoomAt(v, 0.5, 600, vp)
    expect(zoomed.framesPerPx).toBe(200)
    expect(frameAt(zoomed, 600)).toBeCloseTo(frameAt(v, 600))
  })
  it('stops at the limits, still clamped inside the file', () => {
    const v = { start: 0, framesPerPx: 400 }
    const out = zoomAt(v, 0.001, 500, vp)
    expect(out).toEqual({ start: 0, framesPerPx: 480 })
    const inn = zoomAt(v, 1e6, 500, vp)
    expect(inn.framesPerPx).toBeCloseTo(1 / 1.5)
  })
})

describe('scrollBy / centerOn', () => {
  it('scrolls by pixels at the current zoom', () => {
    expect(scrollBy({ start: 1000, framesPerPx: 10 }, 50, vp).start).toBe(1500)
    expect(scrollBy({ start: 1000, framesPerPx: 10 }, -500, vp).start).toBe(0)
  })
  it('centres a frame', () => {
    expect(centerOn({ start: 0, framesPerPx: 10 }, 200_000, vp).start).toBe(200_000 - 5000)
  })
})

describe('visibleRange', () => {
  it('rounds outwards to whole frames', () => {
    expect(visibleRange({ start: 10.4, framesPerPx: 0.75 }, vp)).toEqual({ start: 10, end: 761 })
  })
  it('stays inside the file', () => {
    expect(visibleRange(fitView(vp), vp)).toEqual({ start: 0, end: 480_000 })
  })
})

describe('wheel helpers', () => {
  it('turns lines and pages into pixels', () => {
    expect(wheelPixels(3, 0, 1000)).toBe(3)
    expect(wheelPixels(3, 1, 1000)).toBe(48)
    expect(wheelPixels(1, 2, 1000)).toBe(1000)
  })
  it('zooms in when the wheel goes up, and three notches double', () => {
    expect(wheelZoomFactor(-300)).toBe(2)
    expect(wheelZoomFactor(300)).toBe(0.5)
    expect(wheelZoomFactor(0)).toBe(1)
  })
})
