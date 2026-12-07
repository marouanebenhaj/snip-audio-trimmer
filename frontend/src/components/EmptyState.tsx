import { FolderIcon, WaveIcon } from './Icons'

interface Props {
  onChoose: () => void
  busy: boolean
}

/** What Snip shows before any file is open. */
export function EmptyState({ onChoose, busy }: Props) {
  return (
    <section className="empty">
      <div className="empty__icon">
        <WaveIcon size={44} />
      </div>
      <h1 className="empty__title">Open an audio file</h1>
      <p className="empty__text">Drop a WAV file anywhere in this window, or choose one from your computer.</p>
      <button type="button" className="btn btn--primary" onClick={onChoose} disabled={busy}>
        <FolderIcon size={18} />
        Choose file…
      </button>
      <p className="empty__hint">WAV · PCM 8/16/24/32-bit · 32/64-bit float</p>
    </section>
  )
}
