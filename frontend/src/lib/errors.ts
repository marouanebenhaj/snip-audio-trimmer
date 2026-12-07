// Wails rejects a promise with the Go error's text. Errors meant for the
// user (userError in app.go) are "title\ndetail\ntechnical".

export interface UserMessage {
  title: string
  detail: string
  technical: string
}

/** Turns whatever a rejected Wails call threw into a message for the UI. */
export function toUserMessage(err: unknown): UserMessage {
  const text = err instanceof Error ? err.message : String(err)
  const [title, detail = '', ...rest] = text.split('\n')
  if (rest.length === 0) {
    // Not one of our userErrors: show it as the technical detail.
    return { title: 'Something went wrong', detail: '', technical: text }
  }
  return { title, detail, technical: rest.join('\n') }
}
