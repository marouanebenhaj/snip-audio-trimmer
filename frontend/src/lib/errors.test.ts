import { describe, expect, it } from 'vitest'
import { toUserMessage } from './errors'

describe('toUserMessage', () => {
  it('splits a userError string from Go', () => {
    const msg = toUserMessage('Damaged file\n"a.wav" is damaged.\ndecode: corrupt file: no data chunk (EOF)')
    expect(msg).toEqual({
      title: 'Damaged file',
      detail: '"a.wav" is damaged.',
      technical: 'decode: corrupt file: no data chunk (EOF)',
    })
  })

  it('falls back for plain errors', () => {
    expect(toUserMessage(new Error('boom'))).toEqual({
      title: 'Something went wrong',
      detail: '',
      technical: 'boom',
    })
  })
})
