import { describe, expect, it } from 'vitest'
import { MIN_TICK_SPACING, TICK_STEPS, formatTick, tickStep, tickTimes } from './ticks'

describe('tickStep', () => {
  it('picks the smallest round step with enough room for labels', () => {
    // 10 s on 1000 px = 0.01 s/px → 90 px need 0.9 s → step 1 s.
    expect(tickStep(0.01)).toBe(1)
    // Zoomed in: 1 frame per px at 48 kHz → 90 px ≈ 1.9 ms → step 2 ms.
    expect(tickStep(1 / 48000)).toBe(0.002)
    // A 1-hour file on 1000 px: 3.6 s/px → 324 s → step 10 min.
    expect(tickStep(3.6)).toBe(600)
  })
  it('never gives ticks closer than MIN_TICK_SPACING', () => {
    for (const secondsPerPx of [1e-5, 3e-4, 0.0123, 0.7, 12]) {
      expect(tickStep(secondsPerPx) / secondsPerPx).toBeGreaterThanOrEqual(MIN_TICK_SPACING)
    }
  })
  it('falls back to the largest step for absurd zooms', () => {
    expect(tickStep(1e6)).toBe(TICK_STEPS[TICK_STEPS.length - 1])
  })
})

describe('tickTimes', () => {
  it('lists the multiples of step inside the range', () => {
    expect(tickTimes(0.9, 3.2, 1)).toEqual([1, 2, 3])
    expect(tickTimes(0, 2, 1)).toEqual([0, 1, 2])
  })
  it('does not accumulate floating-point errors', () => {
    expect(tickTimes(0.25, 0.65, 0.1).map((t) => formatTick(t, 0.1))).toEqual(['0:00.3', '0:00.4', '0:00.5', '0:00.6'])
  })
})

describe('formatTick', () => {
  it('shows only the decimals the step needs', () => {
    expect(formatTick(65, 5)).toBe('1:05')
    expect(formatTick(65.5, 0.5)).toBe('1:05.5')
    expect(formatTick(65.25, 0.05)).toBe('1:05.25')
    expect(formatTick(65.25, 0.001)).toBe('1:05.250')
  })
  it('switches to hours', () => {
    expect(formatTick(3725, 60)).toBe('1:02:05')
  })
  it('rounds the whole label once (59.9996 s at 1 ms steps is 1:00.000)', () => {
    expect(formatTick(59.9996, 0.001)).toBe('1:00.000')
  })
})
