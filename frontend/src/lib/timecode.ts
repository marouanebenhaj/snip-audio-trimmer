// Frames ↔ times for the selection fields. Pure functions, tested in
// timecode.test.ts.

import { formatDuration } from './format'

/** Frame → milliseconds, exact (usually a fraction). */
export function frameToMs(frame: number, sampleRate: number): number {
  return (frame * 1000) / sampleRate
}

/** Milliseconds → the nearest frame. */
export function msToFrame(ms: number, sampleRate: number): number {
  return Math.round((ms * sampleRate) / 1000)
}

/**
 * A frame as m:ss.mmm (h:mm:ss.mmm from one hour on), rounded to the
 * NEAREST millisecond, so that a typed time shows up exactly as typed.
 * (formatDuration floors, which is right for a file length but turns a
 * typed 0:01.001 into 0:01.000 at 44.1 kHz.)
 */
export function formatFrameTime(frame: number, sampleRate: number): string {
  return formatDuration(Math.round(frameToMs(frame, sampleRate)))
}

//                  hours        minutes       seconds   fraction
const TIME = /^(?:(?:(\d+):)?(\d+):)?(\d+)(?:\.(\d{1,3}))?$/

/**
 * Parses what the user typed into whole milliseconds, or null if it isn't
 * a time. Accepts h:mm:ss.mmm, m:ss.mmm, ss.mmm and plain seconds; the
 * fraction is optional and has 1 to 3 digits (".5" = 500 ms). Seconds
 * must be below 60 when minutes are given, minutes below 60 when hours are.
 */
export function parseTime(text: string): number | null {
  const m = TIME.exec(text.trim())
  if (!m) return null
  const [, h, min, s, frac] = m
  const hours = h === undefined ? 0 : Number(h)
  const minutes = min === undefined ? 0 : Number(min)
  const seconds = Number(s)
  if (min !== undefined && seconds >= 60) return null
  if (h !== undefined && minutes >= 60) return null
  const millis = frac === undefined ? 0 : Number(frac.padEnd(3, '0'))
  return ((hours * 60 + minutes) * 60 + seconds) * 1000 + millis
}
