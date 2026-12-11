// The selection and everything that changes it: mouse drags, typed times
// and zero-crossing snaps. Pure functions, tested in selection.test.ts;
// components only call them and store the result.
//
// A selection is frames [start, end): start included, end excluded, like
// Go slices and Buffer.Slice. Length = end − start, and "select all" is
// [0, frames). "No selection" is null, never an empty range.

import { frameAt, xAt, type View } from './view'

/** A selected part of the file: frames [start, end), 0 ≤ start < end ≤ frames, whole numbers. */
export interface Selection {
  start: number
  end: number
}

export type Edge = 'start' | 'end'

/** Result of typing a time: the new selection, or why it can't be. */
export type Edit = { ok: true; selection: Selection } | { ok: false; error: string }

/**
 * A drag in progress. One frame stays put (the anchor), the other follows
 * the mouse; the selection is always fromFrames(anchor, mouse frame).
 */
export interface Drag {
  /** The frame that stays put. */
  anchor: number
  /** CSS x where the button went down. */
  downX: number
  /** An existing edge was grabbed (vs a new selection). */
  grabbed: boolean
  /** The mouse moved past DRAG_THRESHOLD (always true when grabbed). */
  moved: boolean
}

/** CSS px the mouse must move before a press becomes a drag. */
export const DRAG_THRESHOLD = 3
/** CSS px around an edge that count as "on the handle". */
export const EDGE_TOLERANCE = 6

/**
 * The only place a selection is made: sorts a and b, rounds them to whole
 * frames, clamps them into the file. Empty → null.
 */
export function fromFrames(a: number, b: number, frames: number): Selection | null {
  const clamp = (f: number) => Math.min(Math.max(Math.round(f), 0), frames)
  const start = clamp(Math.min(a, b))
  const end = clamp(Math.max(a, b))
  return end > start ? { start, end } : null
}

/** The edge within EDGE_TOLERANCE CSS px of x: the nearer one, 'start' on a tie. */
export function edgeAt(sel: Selection, view: View, x: number): Edge | null {
  const ds = Math.abs(xAt(view, sel.start) - x)
  const de = Math.abs(xAt(view, sel.end) - x)
  if (ds <= EDGE_TOLERANCE && ds <= de) return 'start'
  if (de <= EDGE_TOLERANCE) return 'end'
  return null
}

/** Mouse down at CSS x: grab an edge of the selection, or start a new one. */
export function startDrag(sel: Selection | null, view: View, x: number): Drag {
  const edge = sel ? edgeAt(sel, view, x) : null
  if (sel && edge) {
    return { anchor: edge === 'start' ? sel.end : sel.start, downX: x, grabbed: true, moved: true }
  }
  return { anchor: frameAt(view, x), downX: x, grabbed: false, moved: false }
}

/**
 * Mouse moved to CSS x. null = still within DRAG_THRESHOLD of the press,
 * nothing to do yet. Otherwise the updated drag and the new selection.
 */
export function dragTo(
  d: Drag,
  view: View,
  x: number,
  frames: number,
): { drag: Drag; selection: Selection | null } | null {
  if (!d.moved && Math.abs(x - d.downX) < DRAG_THRESHOLD) return null
  return { drag: d.moved ? d : { ...d, moved: true }, selection: fromFrames(d.anchor, frameAt(view, x), frames) }
}

/** The edge that follows the mouse: the one that isn't the anchor. */
export function movingEdge(d: Drag, sel: Selection, frames: number): Edge {
  return sel.start === clampFrame(d.anchor, frames) ? 'end' : 'start'
}

function clampFrame(frame: number, frames: number): number {
  return Math.min(Math.max(Math.round(frame), 0), frames)
}

/** Typed a start time. Without a selection, the end is the end of the file. */
export function withStart(sel: Selection | null, frame: number, frames: number): Edit {
  const start = clampFrame(frame, frames)
  const end = sel ? sel.end : frames
  if (start >= end) return { ok: false, error: 'Start must be before the end' }
  return { ok: true, selection: { start, end } }
}

/** Typed an end time. Without a selection, the start is 0. Past the file = to the end. */
export function withEnd(sel: Selection | null, frame: number, frames: number): Edit {
  const end = clampFrame(frame, frames)
  const start = sel ? sel.start : 0
  if (end <= start) return { ok: false, error: 'End must be after the start' }
  return { ok: true, selection: { start, end } }
}

/**
 * Go answered "move the edge at from to to". The answer arrives later, so
 * the selection may have changed meanwhile: only an edge that still equals
 * from moves (start first). Otherwise, or if the result would be empty,
 * the selection is returned unchanged.
 */
export function snapEdge(sel: Selection | null, from: number, to: number): Selection | null {
  if (!sel) return sel
  let next: Selection
  if (sel.start === from) next = { start: to, end: sel.end }
  else if (sel.end === from) next = { start: sel.start, end: to }
  else return sel
  return next.end > next.start ? next : sel
}
