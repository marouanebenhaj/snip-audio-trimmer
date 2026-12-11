import { describe, expect, it } from 'vitest'
import {
  DRAG_THRESHOLD,
  dragTo,
  edgeAt,
  fromFrames,
  movingEdge,
  snapEdge,
  startDrag,
  withEnd,
  withStart,
  type Drag,
} from './selection'
import type { View } from './view'

const FRAMES = 10_000
// 10 frames per CSS px, scrolled 1000 frames in: x = (frame − 1000) / 10.
const view: View = { start: 1000, framesPerPx: 10 }

describe('fromFrames', () => {
  it('sorts the two frames', () => {
    expect(fromFrames(500, 200, FRAMES)).toEqual({ start: 200, end: 500 })
  })
  it('rounds to whole frames', () => {
    expect(fromFrames(1.4, 7.6, FRAMES)).toEqual({ start: 1, end: 8 })
  })
  it('clamps into the file (rounding before clamping)', () => {
    expect(fromFrames(-3.7, FRAMES + 2, FRAMES)).toEqual({ start: 0, end: FRAMES })
  })
  it('returns null when empty', () => {
    expect(fromFrames(5, 5, FRAMES)).toBeNull()
    expect(fromFrames(5.1, 4.9, FRAMES)).toBeNull() // both round to 5
    expect(fromFrames(-10, -2, FRAMES)).toBeNull() // both clamp to 0
    expect(fromFrames(FRAMES + 1, FRAMES + 9, FRAMES)).toBeNull()
  })
})

describe('edgeAt', () => {
  const sel = { start: 2000, end: 3000 } // x = 100 and 200
  it('finds an edge within the tolerance', () => {
    expect(edgeAt(sel, view, 100)).toBe('start')
    expect(edgeAt(sel, view, 105)).toBe('start')
    expect(edgeAt(sel, view, 194)).toBe('end')
  })
  it('finds nothing farther away', () => {
    expect(edgeAt(sel, view, 107)).toBeNull()
    expect(edgeAt(sel, view, 150)).toBeNull()
  })
  it('picks the nearer edge when both are in reach, start on a tie', () => {
    const tiny = { start: 2000, end: 2060 } // x = 100 and 106
    expect(edgeAt(tiny, view, 102)).toBe('start')
    expect(edgeAt(tiny, view, 104)).toBe('end')
    expect(edgeAt(tiny, view, 103)).toBe('start')
  })
})

describe('startDrag + dragTo', () => {
  it('a new selection grows from the press once past the threshold', () => {
    const d = startDrag(null, view, 50) // frame 1500
    expect(d).toEqual({ anchor: 1500, downX: 50, grabbed: false, moved: false })
    expect(dragTo(d, view, 50 + DRAG_THRESHOLD - 0.5, FRAMES)).toBeNull()
    const r = dragTo(d, view, 80, FRAMES)
    expect(r?.selection).toEqual({ start: 1500, end: 1800 })
    expect(r?.drag.moved).toBe(true)
    // once moved, small moves count too
    expect(dragTo(r!.drag, view, 51, FRAMES)?.selection).toEqual({ start: 1500, end: 1510 })
  })
  it('dragging to the left of the press works', () => {
    const d = startDrag(null, view, 50)
    expect(dragTo(d, view, 20, FRAMES)?.selection).toEqual({ start: 1200, end: 1500 })
  })
  it('does not mutate the drag', () => {
    const d = startDrag(null, view, 50)
    dragTo(d, view, 80, FRAMES)
    expect(d.moved).toBe(false)
  })
  it('grabbing the start handle anchors the end', () => {
    const sel = { start: 2000, end: 3000 }
    const d = startDrag(sel, view, 102)
    expect(d).toEqual({ anchor: 3000, downX: 102, grabbed: true, moved: true })
    expect(dragTo(d, view, 103, FRAMES)?.selection).toEqual({ start: 2030, end: 3000 })
    expect(movingEdge(d, { start: 2030, end: 3000 }, FRAMES)).toBe('start')
  })
  it('a handle dragged past the other edge swaps', () => {
    const sel = { start: 2000, end: 3000 }
    const d = startDrag(sel, view, 200) // the end handle, anchor 2000
    expect(d.anchor).toBe(2000)
    const r = dragTo(d, view, 50, FRAMES)
    expect(r?.selection).toEqual({ start: 1500, end: 2000 })
    expect(movingEdge(d, r!.selection!, FRAMES)).toBe('start')
  })
  it('clamps a drag outside the canvas into the file', () => {
    const d = startDrag(null, view, 50)
    expect(dragTo(d, view, -500, FRAMES)?.selection).toEqual({ start: 0, end: 1500 })
    expect(dragTo(d, view, 5000, FRAMES)?.selection).toEqual({ start: 1500, end: FRAMES })
  })
  it('collapsing back onto the anchor gives no selection', () => {
    const d: Drag = { anchor: 1500, downX: 50, grabbed: false, moved: true }
    expect(dragTo(d, view, 50, FRAMES)).toEqual({ drag: d, selection: null })
  })
})

describe('withStart / withEnd', () => {
  const sel = { start: 2000, end: 3000 }
  it('moves one edge', () => {
    expect(withStart(sel, 2500, FRAMES)).toEqual({ ok: true, selection: { start: 2500, end: 3000 } })
    expect(withEnd(sel, 4000, FRAMES)).toEqual({ ok: true, selection: { start: 2000, end: 4000 } })
  })
  it('without a selection, the other edge is the start or end of the file', () => {
    expect(withStart(null, 2500, FRAMES)).toEqual({ ok: true, selection: { start: 2500, end: FRAMES } })
    expect(withEnd(null, 2500, FRAMES)).toEqual({ ok: true, selection: { start: 0, end: 2500 } })
  })
  it('clamps past the end of the file', () => {
    expect(withEnd(sel, 99_999, FRAMES)).toEqual({ ok: true, selection: { start: 2000, end: FRAMES } })
  })
  it('refuses a start at or after the end, an end at or before the start', () => {
    expect(withStart(sel, 3000, FRAMES)).toEqual({ ok: false, error: 'Start must be before the end' })
    expect(withEnd(sel, 1999, FRAMES)).toEqual({ ok: false, error: 'End must be after the start' })
    expect(withStart(null, 99_999, FRAMES)).toEqual({ ok: false, error: 'Start must be before the end' })
    expect(withEnd(null, 0, FRAMES)).toEqual({ ok: false, error: 'End must be after the start' })
  })
})

describe('snapEdge', () => {
  const sel = { start: 2000, end: 3000 }
  it('moves the edge that still equals from', () => {
    expect(snapEdge(sel, 2000, 1990)).toEqual({ start: 1990, end: 3000 })
    expect(snapEdge(sel, 3000, 3007)).toEqual({ start: 2000, end: 3007 })
  })
  it('ignores a late answer for an edge that has moved since', () => {
    expect(snapEdge(sel, 2500, 2490)).toBe(sel)
    expect(snapEdge(null, 2000, 1990)).toBeNull()
  })
  it('never makes the selection empty', () => {
    const tiny = { start: 2000, end: 2005 }
    expect(snapEdge(tiny, 2000, 2005)).toBe(tiny)
    expect(snapEdge(tiny, 2005, 1999)).toBe(tiny)
  })
})
