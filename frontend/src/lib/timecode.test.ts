import { describe, expect, it } from 'vitest'
import { formatFrameTime, frameToMs, msToFrame, parseTime } from './timecode'

describe('frameToMs / msToFrame', () => {
  it('converts exactly', () => {
    expect(frameToMs(48_000, 48_000)).toBe(1000)
    expect(frameToMs(441, 44_100)).toBe(10)
    expect(frameToMs(1, 44_100)).toBeCloseTo(0.022675736)
  })
  it('rounds to the nearest frame', () => {
    expect(msToFrame(1001, 44_100)).toBe(44_144) // 44 144.1
    expect(msToFrame(1, 44_100)).toBe(44) // 44.1
    expect(msToFrame(0.5, 3000)).toBe(2) // 1.5 rounds up
  })
})

describe('formatFrameTime', () => {
  it('formats m:ss.mmm and h:mm:ss.mmm', () => {
    expect(formatFrameTime(0, 48_000)).toBe('0:00.000')
    expect(formatFrameTime(83.456 * 48_000, 48_000)).toBe('1:23.456')
    expect(formatFrameTime(3_723_004 * 48, 48_000)).toBe('1:02:03.004')
  })
  it('rounds to the nearest millisecond (a floor would show 0:01.000)', () => {
    // 0:01.001 at 44.1 kHz → frame 44 144 → 1000.998 ms
    expect(formatFrameTime(44_144, 44_100)).toBe('0:01.001')
  })
  it('round-trips every typed millisecond at common rates', () => {
    for (const rate of [8000, 22_050, 44_100, 48_000, 96_000]) {
      for (let ms = 0; ms < 3000; ms += 7) {
        const text = formatFrameTime(msToFrame(ms, rate), rate)
        expect(parseTime(text)).toBe(ms)
      }
    }
  })
})

describe('parseTime', () => {
  it.each([
    ['1:23.456', 83_456],
    ['01:23.456', 83_456],
    ['  1:23.456  ', 83_456],
    ['1:02:03.004', 3_723_004],
    ['83.456', 83_456],
    ['83', 83_000],
    ['1:23', 83_000],
    ['1:23.5', 83_500],
    ['1:23.05', 83_050],
    ['0:00.000', 0],
    ['99:00', 5_940_000],
  ])('%s → %d ms', (text, ms) => {
    expect(parseTime(text)).toBe(ms)
  })

  it.each(['', '   ', 'abc', '1:60', '1:60:00', '-1', '1:23.4567', '1::23', '1:23.', 'x1:23', '1:23x', '.5'])(
    'rejects %j',
    (text) => {
      expect(parseTime(text)).toBeNull()
    },
  )
})
