import type { CSSProperties } from 'react'
import { EmptyState } from './components/EmptyState'
import { ErrorBanner } from './components/ErrorBanner'
import { FileInfoPanel } from './components/FileInfoPanel'
import { WaveIcon } from './components/Icons'
import { TopBar } from './components/TopBar'
import { Waveform } from './components/Waveform'
import { useAudioFile } from './hooks/useAudioFile'

export default function App() {
  const { file, openingName, error, chooseFile, dismissError } = useAudioFile()
  const busy = openingName !== null

  return (
    // The whole window is a drop target. While a file is dragged over it,
    // Wails adds the class `wails-drop-target-active`, and CSS shows the
    // overlay (see .drop-overlay in style.css).
    <div className="app" style={{ '--wails-drop-target': 'drop' } as CSSProperties}>
      <TopBar openingName={openingName} showOpen={file !== null} onChoose={chooseFile} />

      <main className={file ? 'main main--file' : 'main'}>
        {error && <ErrorBanner error={error} onDismiss={dismissError} />}
        {file ? (
          <>
            <FileInfoPanel file={file} />
            {/* key: a different file gets a fresh view and fresh peaks */}
            <Waveform key={`${file.path}|${file.sizeBytes}|${file.frames}`} file={file} />
          </>
        ) : (
          <EmptyState onChoose={chooseFile} busy={busy} />
        )}
      </main>

      <div className="drop-overlay" aria-hidden="true">
        <div className="drop-overlay__card">
          <WaveIcon size={40} />
          <span>Drop to open</span>
        </div>
      </div>
    </div>
  )
}
