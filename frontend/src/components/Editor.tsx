import { useState } from 'react'
import type { FileInfo } from '../hooks/useAudioFile'
import type { Selection } from '../lib/selection'
import { SelectionBar } from './SelectionBar'
import { Waveform } from './Waveform'

interface Props {
  file: FileInfo
}

/**
 * The editing area for one open file. It owns the state that several
 * children need: the selection (drawn and dragged in Waveform, typed in
 * SelectionBar; played and exported in later features) and the snap
 * setting. State flows down as props, changes come back up as callbacks.
 *
 * Mount it with key={file identity}: a new file then gets a fresh
 * selection, view and peaks without any reset code.
 */
export function Editor({ file }: Props) {
  const [selection, setSelection] = useState<Selection | null>(null)
  const [snap, setSnap] = useState(false)

  return (
    <>
      <Waveform file={file} selection={selection} onSelectionChange={setSelection} snap={snap} />
      <SelectionBar
        file={file}
        selection={selection}
        onChange={setSelection}
        snap={snap}
        onSnapChange={setSnap}
      />
    </>
  )
}
