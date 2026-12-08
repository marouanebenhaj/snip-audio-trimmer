import { describe, expect, it } from 'vitest'
import { latest } from './latest'

/** A fake Go call whose answers we release by hand. */
function controlledFetch() {
  const calls: { k: number; resolve: (r: string) => void; reject: (e: Error) => void }[] = []
  const fetch = (k: number) =>
    new Promise<string>((resolve, reject) => {
      calls.push({ k, resolve, reject })
    })
  return { calls, fetch }
}

// Let the .then/.finally chains run.
const flush = () => new Promise((r) => setTimeout(r, 0))

describe('latest', () => {
  it('sends the first request right away', () => {
    const { calls, fetch } = controlledFetch()
    latest(fetch, () => {}, () => {}).request(1)
    expect(calls.map((c) => c.k)).toEqual([1])
  })

  it('keeps only the newest request while one is in flight', async () => {
    const { calls, fetch } = controlledFetch()
    const results: string[] = []
    const q = latest(fetch, (r) => results.push(r), () => {})
    q.request(1)
    q.request(2)
    q.request(3)
    q.request(4)
    expect(calls.map((c) => c.k)).toEqual([1]) // 2, 3, 4 wait

    calls[0].resolve('one')
    await flush()
    expect(results).toEqual(['one'])
    expect(calls.map((c) => c.k)).toEqual([1, 4]) // 2 and 3 were skipped

    calls[1].resolve('four')
    await flush()
    expect(results).toEqual(['one', 'four'])
  })

  it('reports errors and carries on', async () => {
    const { calls, fetch } = controlledFetch()
    const errors: unknown[] = []
    const q = latest(fetch, () => {}, (e) => errors.push(e))
    q.request(1)
    q.request(2)
    calls[0].reject(new Error('boom'))
    await flush()
    expect(errors).toHaveLength(1)
    expect(calls.map((c) => c.k)).toEqual([1, 2])
  })

  it('drops answers and pending requests after dispose', async () => {
    const { calls, fetch } = controlledFetch()
    const results: string[] = []
    const q = latest(fetch, (r) => results.push(r), () => {})
    q.request(1)
    q.request(2)
    q.dispose()
    calls[0].resolve('late')
    await flush()
    expect(results).toEqual([])
    expect(calls).toHaveLength(1)
    q.request(3)
    expect(calls).toHaveLength(1)
  })
})
