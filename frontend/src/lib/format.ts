// Pure formatting helpers for the file-info panel. No React, no Wails,
// so they are unit-tested in format.test.ts.

/** Formats a duration as m:ss.mmm, or h:mm:ss.mmm from one hour on. */
export function formatDuration(ms: number): string {
  const total = Math.max(0, Math.floor(ms))
  const millis = total % 1000
  const seconds = Math.floor(total / 1000) % 60
  const minutes = Math.floor(total / 60_000) % 60
  const hours = Math.floor(total / 3_600_000)

  const mmm = String(millis).padStart(3, '0')
  const ss = String(seconds).padStart(2, '0')
  if (hours > 0) {
    return `${hours}:${String(minutes).padStart(2, '0')}:${ss}.${mmm}`
  }
  return `${minutes}:${ss}.${mmm}`
}

/** 44100 → "44.1 kHz", 48000 → "48 kHz", 22050 → "22.05 kHz". */
export function formatSampleRate(hz: number): string {
  if (hz < 1000) return `${hz} Hz`
  return `${Number((hz / 1000).toFixed(3))} kHz`
}

/** 1 → "Mono", 2 → "Stereo", n → "n channels". */
export function formatChannels(n: number): string {
  if (n === 1) return 'Mono'
  if (n === 2) return 'Stereo'
  return `${n} channels`
}

/**
 * 16, "PCM" → "16-bit"; 32, "IEEE float" → "32-bit float".
 * 0 means the format has no bit depth (MP3 is lossy) → "Lossy".
 */
export function formatBitDepth(bits: number, codec: string): string {
  if (bits === 0) return 'Lossy'
  return codec === 'IEEE float' ? `${bits}-bit float` : `${bits}-bit`
}

/** File sizes the way Windows Explorer shows them (1 KB = 1024 bytes). */
export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} bytes`
  const units = ['KB', 'MB', 'GB', 'TB']
  let value = bytes / 1024
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  const digits = value < 10 ? 2 : value < 100 ? 1 : 0
  return `${Number(value.toFixed(digits))} ${units[unit]}`
}

/** 1234567 → "1,234,567". */
export function formatCount(n: number): string {
  return n.toLocaleString('en-US')
}
