import type { UserMessage } from '../lib/errors'
import { AlertIcon, CloseIcon } from './Icons'

interface Props {
  error: UserMessage
  onDismiss: () => void
}

/** A dismissible error message, with the technical details folded away. */
export function ErrorBanner({ error, onDismiss }: Props) {
  return (
    <div className="banner banner--error" role="alert">
      <span className="banner__icon">
        <AlertIcon />
      </span>
      <div className="banner__body">
        <p className="banner__title">{error.title}</p>
        {error.detail && <p className="banner__text">{error.detail}</p>}
        {error.technical && (
          <details className="banner__details">
            <summary>Technical details</summary>
            <code>{error.technical}</code>
          </details>
        )}
      </div>
      <button type="button" className="icon-btn" onClick={onDismiss} aria-label="Dismiss error">
        <CloseIcon size={18} />
      </button>
    </div>
  )
}
