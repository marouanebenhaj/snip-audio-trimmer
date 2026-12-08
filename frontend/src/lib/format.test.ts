import { describe, expect, it } from 'vitest'
import {
  formatBitDepth,
  formatBytes,
  formatChannels,
  formatCount,
  formatDuration,
  formatSampleRate,
} from './format'

describe('formatDuration', () => {
  it.each([
    [0, '0:00.000'],
    [62.5, '0:00.062'],
    [1500, '0:01.500'],
    [61_001, '1:01.001'],
    [599_999, '9:59.999'],
    [3_600_000, '1:00:00.000'],
    [3_723_004, '1:02:03.004'],
    [-5, '0:00.000'],
  ])('%d ms → %s', (ms, want) => {
    expect(formatDuration(ms)).toBe(want)
  })
})

describe('formatSampleRate', () => {
  it.each([
    [8000, '8 kHz'],
    [22050, '22.05 kHz'],
    [44100, '44.1 kHz'],
    [48000, '48 kHz'],
    [96000, '96 kHz'],
    [500, '500 Hz'],
  ])('%d → %s', (hz, want) => {
    expect(formatSampleRate(hz)).toBe(want)
  })
})

describe('formatChannels', () => {
  it.each([
    [1, 'Mono'],
    [2, 'Stereo'],
    [6, '6 channels'],
  ])('%d → %s', (n, want) => {
    expect(formatChannels(n)).toBe(want)
  })
})

describe('formatBitDepth', () => {
  it('names float formats', () => {
    expect(formatBitDepth(16, 'PCM')).toBe('16-bit')
    expect(formatBitDepth(32, 'IEEE float')).toBe('32-bit float')
  })
  it('shows lossy formats, which have no bit depth', () => {
    expect(formatBitDepth(0, 'MPEG Layer III')).toBe('Lossy')
  })
})

describe('formatBytes', () => {
  it.each([
    [0, '0 bytes'],
    [1023, '1023 bytes'],
    [1024, '1 KB'],
    [1536, '1.5 KB'],
    [10 * 1024 * 1024, '10 MB'],
    [635_040_044, '606 MB'],
    [3 * 1024 ** 3, '3 GB'],
  ])('%d → %s', (bytes, want) => {
    expect(formatBytes(bytes)).toBe(want)
  })
})

describe('formatCount', () => {
  it('adds thousands separators', () => {
    expect(formatCount(1234567)).toBe('1,234,567')
  })
})
