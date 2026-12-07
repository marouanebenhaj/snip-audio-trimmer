import { useCallback, useEffect, useRef, useState } from 'react'
import { ChooseFile, OpenPath } from '../../wailsjs/go/main/App'
import type { main } from '../../wailsjs/go/models'
import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime'
import { toUserMessage, type UserMessage } from '../lib/errors'

export type FileInfo = main.FileInfo

/** The last part of a Windows or POSIX path. */
export function baseName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path
}

/**
 * Everything about opening a file: the Open button, drag-and-drop, the
 * loading state and errors. Components only render what it returns.
 */
export function useAudioFile() {
  const [file, setFile] = useState<FileInfo | null>(null)
  const [openingName, setOpeningName] = useState<string | null>(null)
  const [error, setError] = useState<UserMessage | null>(null)

  // Each open gets a number. If the user drops a second file while the
  // first is still decoding, the older result arrives late and is ignored.
  const latest = useRef(0)

  const openPath = useCallback(async (path: string) => {
    const id = ++latest.current
    setOpeningName(baseName(path))
    setError(null)
    try {
      const info = await OpenPath(path)
      if (id === latest.current) setFile(info)
    } catch (err) {
      if (id === latest.current) setError(toUserMessage(err))
    } finally {
      if (id === latest.current) setOpeningName(null)
    }
  }, [])

  const chooseFile = useCallback(async () => {
    try {
      const path = await ChooseFile()
      if (path) await openPath(path)
    } catch (err) {
      setError(toUserMessage(err))
    }
  }, [openPath])

  // Native drag-and-drop. `true` = only elements with the CSS property
  // --wails-drop-target: drop accept files (our whole app shell does).
  useEffect(() => {
    OnFileDrop((_x, _y, paths) => {
      if (paths.length > 0) void openPath(paths[0])
    }, true)
    return () => OnFileDropOff()
  }, [openPath])

  const dismissError = useCallback(() => setError(null), [])

  return { file, openingName, error, chooseFile, dismissError }
}
