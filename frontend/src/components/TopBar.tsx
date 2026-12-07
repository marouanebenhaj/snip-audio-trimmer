import { FolderIcon, WaveIcon } from './Icons'

interface Props {
  openingName: string | null
  showOpen: boolean
  onChoose: () => void
}

/** App name, the "opening…" status and the Open button. */
export function TopBar({ openingName, showOpen, onChoose }: Props) {
  return (
    <header className="topbar">
      <div className="brand">
        <span className="brand__mark">
          <WaveIcon size={18} />
        </span>
        <span className="brand__name">Snip</span>
      </div>

      <div className="topbar__status" role="status" aria-live="polite">
        {openingName && (
          <span className="opening">
            <span className="spinner" aria-hidden="true" />
            Opening {openingName}…
          </span>
        )}
      </div>

      {showOpen && (
        <button type="button" className="btn" onClick={onChoose} disabled={openingName !== null}>
          <FolderIcon size={18} />
          Open…
        </button>
      )}
    </header>
  )
}
