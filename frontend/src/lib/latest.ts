// "Only the newest request matters": a tiny request queue for data that
// follows the view (waveform peaks now, the spectrogram later). Pure
// TypeScript, tested in latest.test.ts.
//
// While the user scrolls, the view changes ~60 times a second. Sending a
// Go call for each would queue up dozens of answers for views that are
// already gone. Instead:
//
//   - at most ONE request is in flight;
//   - while it runs, new requests only replace the "next" slot, so the
//     ones in between are skipped;
//   - when the running one finishes, the next one (the newest) is sent.
//
// Every answer is still delivered (it is newer than what's on screen, so
// it's useful while waiting); the caller places it by its frames.

export interface Latest<K> {
  /** Ask for k. Sent now if idle, otherwise kept as the next request. */
  request(k: K): void
  /** Stop: pending answers are dropped, nothing new is sent. */
  dispose(): void
}

export function latest<K, R>(
  fetch: (k: K) => Promise<R>,
  onResult: (r: R) => void,
  onError: (err: unknown) => void,
): Latest<K> {
  let busy = false
  let next: { k: K } | null = null // wrapped, so a falsy key still counts
  let disposed = false

  const send = (k: K) => {
    busy = true
    fetch(k)
      .then((r) => {
        if (!disposed) onResult(r)
      })
      .catch((err: unknown) => {
        if (!disposed) onError(err)
      })
      .finally(() => {
        busy = false
        if (next && !disposed) {
          const n = next
          next = null
          send(n.k)
        }
      })
  }

  return {
    request(k) {
      if (disposed) return
      if (busy) next = { k }
      else send(k)
    },
    dispose() {
      disposed = true
      next = null
    },
  }
}
