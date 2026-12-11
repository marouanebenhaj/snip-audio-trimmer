import { useId, useRef, useState, type KeyboardEvent } from 'react'
import { formatFrameTime, msToFrame, parseTime } from '../lib/timecode'

interface Props {
  /** "Start" / "End": shown next to the field. */
  label: string
  /** A frame, or null = nothing to show (no selection). */
  value: number | null
  sampleRate: number
  /** Called with the parsed frame. Returns an error to show, or null if accepted. */
  onCommit: (frame: number) => string | null
}

const FORMAT_HINT = 'Use m:ss.mmm, e.g. 1:23.456'

/**
 * One m:ss.mmm input for a value it doesn't own.
 *
 * draft is null while the user isn't typing: the field then shows the
 * real value, so it can never fall out of step with a drag. While typing
 * it holds the text as typed. Enter (or leaving the field) commits,
 * Escape reverts. A bad value keeps the text, outlined, with the reason
 * as a tooltip; leaving the field with a bad value reverts it.
 */
export function TimeField({ label, value, sampleRate, onCommit }: Props) {
  const id = useId()
  const [draft, setDraft] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  // Escape blurs the field, and blur fires synchronously, before React
  // has re-rendered with draft = null: without this flag, onBlur would
  // still see the old draft and commit what Escape meant to throw away.
  const escaping = useRef(false)

  const revert = () => {
    setDraft(null)
    setError(null)
  }

  /** Tries the draft; returns whether it was accepted. */
  const commit = (): boolean => {
    if (draft === null) return true
    const ms = parseTime(draft)
    if (ms === null) {
      setError(FORMAT_HINT)
      return false
    }
    const err = onCommit(msToFrame(ms, sampleRate))
    if (err !== null) {
      setError(err)
      return false
    }
    revert()
    return true
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter') {
      commit()
    } else if (e.key === 'Escape') {
      revert()
      escaping.current = true
      e.currentTarget.blur()
      escaping.current = false
    }
  }

  const shown = draft ?? (value === null ? '' : formatFrameTime(value, sampleRate))

  return (
    <label className="time-field" htmlFor={id}>
      <span className="time-field__label">{label}</span>
      <input
        id={id}
        className="time-field__input"
        value={shown}
        placeholder="0:00.000"
        inputMode="decimal"
        spellCheck={false}
        autoComplete="off"
        aria-invalid={error !== null}
        title={error ?? undefined}
        onChange={(e) => {
          setDraft(e.target.value)
          setError(null)
        }}
        onKeyDown={onKeyDown}
        onBlur={() => {
          if (escaping.current) return
          if (!commit()) revert()
        }}
      />
    </label>
  )
}
