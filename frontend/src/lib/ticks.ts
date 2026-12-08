// The time ruler above the waveform: where the ticks go and what they say.
// Pure functions, tested in ticks.test.ts.

/** "Round" tick steps in seconds, from 1 ms to 1 hour. Only these are
 * used, so labels read 0:05, 0:10, 0:15… and never 0:07.3. */
export const TICK_STEPS = [
  0.001, 0.002, 0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600,
]

/** Labels need about this much room (CSS px) between two ticks. */
export const MIN_TICK_SPACING = 90

/**
 * The smallest round step whose ticks are at least MIN_TICK_SPACING CSS
 * pixels apart at this zoom (secondsPerPx = framesPerPx / sampleRate).
 */
export function tickStep(secondsPerPx: number): number {
  const wanted = MIN_TICK_SPACING * secondsPerPx
  return TICK_STEPS.find((s) => s >= wanted) ?? TICK_STEPS[TICK_STEPS.length - 1]
}

/**
 * The tick times (seconds) inside [from, to]: every multiple of step.
 * Ticks are computed as i · step, not by adding step repeatedly, so
 * floating-point errors don't pile up (0.1 + 0.1 + 0.1 ≠ 0.3).
 */
export function tickTimes(from: number, to: number, step: number): number[] {
  // The 1e-9 keeps a tick that lands on `from` despite rounding noise;
  // "+ 0" turns the -0 that Math.ceil(-1e-9) gives into 0.
  const first = Math.ceil(from / step - 1e-9) + 0
  const last = Math.floor(to / step + 1e-9)
  const ticks: number[] = []
  for (let i = first; i <= last; i++) ticks.push(i * step)
  return ticks
}

/**
 * A tick label with only as many decimals as the step needs:
 * step 5 s → "1:05", step 0.5 s → "1:05.5", step 0.01 s → "1:05.25",
 * step 0.001 s → "1:05.250". From one hour on: "1:02:05".
 */
export function formatTick(seconds: number, step: number): string {
  const decimals = step >= 1 ? 0 : step >= 0.1 ? 1 : step >= 0.01 ? 2 : 3
  // Work in whole units of the last decimal, so rounding happens once.
  const unit = 10 ** decimals
  const total = Math.round(seconds * unit)
  const frac = total % unit
  const whole = Math.floor(total / unit)
  const s = whole % 60
  const m = Math.floor(whole / 60) % 60
  const h = Math.floor(whole / 3600)

  const ss = String(s).padStart(2, '0')
  const tail = decimals > 0 ? '.' + String(frac).padStart(decimals, '0') : ''
  if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${ss}${tail}`
  return `${m}:${ss}${tail}`
}
