import type { FileInfo } from '../hooks/useAudioFile'
import { withEnd, withStart, type Edit, type Selection } from '../lib/selection'
import { formatFrameTime } from '../lib/timecode'
import { TimeField } from './TimeField'

interface Props {
  file: FileInfo
  selection: Selection | null
  onChange: (s: Selection | null) => void
  snap: boolean
  onSnapChange: (snap: boolean) => void
}

/**
 * The row under the waveform: exact Start / End times you can type,
 * the Length, Select all / Clear, and the snap-to-zero-crossings switch.
 * Typed times are never snapped: you get exactly what you typed.
 */
export function SelectionBar({ file, selection, onChange, snap, onSnapChange }: Props) {
  // Accept the edit, or hand its error to the field that made it.
  const apply = (r: Edit): string | null => {
    if (!r.ok) return r.error
    onChange(r.selection)
    return null
  }

  return (
    <div className="selection-bar" role="group" aria-label="Selection">
      <TimeField
        label="Start"
        value={selection?.start ?? null}
        sampleRate={file.sampleRate}
        onCommit={(f) => apply(withStart(selection, f, file.frames))}
      />
      <TimeField
        label="End"
        value={selection?.end ?? null}
        sampleRate={file.sampleRate}
        onCommit={(f) => apply(withEnd(selection, f, file.frames))}
      />
      <div className="selection-bar__length">
        <span className="time-field__label">Length</span>
        <span className="selection-bar__value">
          {selection ? formatFrameTime(selection.end - selection.start, file.sampleRate) : '–'}
        </span>
      </div>

      <div className="selection-bar__buttons">
        <button type="button" className="btn btn--small" onClick={() => onChange({ start: 0, end: file.frames })}>
          Select all
        </button>
        <button type="button" className="btn btn--small" onClick={() => onChange(null)} disabled={!selection}>
          Clear
        </button>
      </div>

      <label className="selection-bar__snap" title="When you release a dragged edge, move it to where the wave crosses zero, so the cut doesn't click">
        <input type="checkbox" checked={snap} onChange={(e) => onSnapChange(e.target.checked)} />
        Snap to zero crossings
      </label>
    </div>
  )
}
