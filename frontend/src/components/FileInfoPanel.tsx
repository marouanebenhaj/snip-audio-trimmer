import type { FileInfo } from '../hooks/useAudioFile'
import {
  formatBitDepth,
  formatBytes,
  formatChannels,
  formatCount,
  formatDuration,
  formatSampleRate,
} from '../lib/format'
import { WarningIcon } from './Icons'

interface Props {
  file: FileInfo
}

/** Name, path and the technical facts of the open file. */
export function FileInfoPanel({ file }: Props) {
  const stats: [label: string, value: string][] = [
    ['Sample rate', formatSampleRate(file.sampleRate)],
    ['Channels', formatChannels(file.channels)],
    ['Bit depth', formatBitDepth(file.bitDepth, file.codec)],
    ['Format', `${file.format} · ${file.codec}`],
    ['Frames', formatCount(file.frames)],
    ['File size', formatBytes(file.sizeBytes)],
  ]

  return (
    <section className="file" aria-label="Open file">
      <header className="file__header">
        <div className="file__names">
          <h1 className="file__name" title={file.name}>
            {file.name}
          </h1>
          <p className="file__path" title={file.path}>
            {file.path}
          </p>
        </div>
        <div className="file__duration">
          <span className="file__duration-label">Duration</span>
          <span className="file__duration-value">{formatDuration(file.durationMs)}</span>
        </div>
      </header>

      {file.truncated && (
        <div className="banner banner--warning" role="status">
          <span className="banner__icon">
            <WarningIcon />
          </span>
          <div className="banner__body">
            <p className="banner__title">Only part of this file could be read</p>
            <p className="banner__text">
              The file ends early or is damaged partway through, so only the audio before that point was loaded. This
              often happens when a recording or download was interrupted.
            </p>
          </div>
        </div>
      )}

      <dl className="stats">
        {stats.map(([label, value]) => (
          <div className="stat" key={label}>
            <dt className="stat__label">{label}</dt>
            <dd className="stat__value">{value}</dd>
          </div>
        ))}
      </dl>
    </section>
  )
}
