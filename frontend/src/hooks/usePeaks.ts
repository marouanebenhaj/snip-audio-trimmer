import { useEffect, useRef, useState } from 'react'
import { Waveform } from '../../wailsjs/go/main/App'
import { latest, type Latest } from '../lib/latest'
import type { Peaks } from '../lib/waveformGeometry'

/** What to ask Go for: frames [start, end) in `columns` columns. */
export interface PeaksRequest {
  start: number
  end: number
  columns: number
}

/**
 * Fetches waveform peaks from Go (App.Waveform) for the newest request and
 * returns the newest answer, or null before the first one arrives.
 *
 * - Only one call is in flight; requests made meanwhile collapse into the
 *   newest one (lib/latest.ts). Scrolling at 60 events/s costs at most one
 *   Go call per answer, not 60.
 * - The answer can be for an older view than the one on screen. That's
 *   fine: the canvas places columns by their frames (waveformGeometry.ts).
 * - Errors mean a frontend bug (Go rejects bad ranges), so they're logged,
 *   not shown; the last good peaks stay on screen.
 *
 * Mount one usePeaks per file (the Waveform component is keyed by file),
 * so answers for a previous file can't land here.
 */
export function usePeaks(req: PeaksRequest | null): Peaks | null {
  const [peaks, setPeaks] = useState<Peaks | null>(null)
  const queue = useRef<Latest<PeaksRequest> | null>(null)

  useEffect(() => {
    const q = latest(
      (r: PeaksRequest) => Waveform(r.start, r.end, r.columns),
      setPeaks,
      (err) => console.warn('waveform request failed:', err),
    )
    queue.current = q
    return () => {
      q.dispose()
      queue.current = null
    }
  }, [])

  const start = req?.start
  const end = req?.end
  const columns = req?.columns
  useEffect(() => {
    if (start === undefined || end === undefined || columns === undefined) return
    queue.current?.request({ start, end, columns })
  }, [start, end, columns])

  return peaks
}
