import { useEffect, useRef } from 'react'
import type { FileInfo } from '../hooks/useAudioFile'
import { useCanvasSize } from '../hooks/useCanvasSize'
import { usePeaks } from '../hooks/usePeaks'
import { drawWaveform, readTheme } from '../lib/drawWaveform'
import type { Selection } from '../lib/selection'
import { centerOn, fitView, type View } from '../lib/view'

interface Props {
  file: FileInfo
  /** The main waveform's view, shown as a highlighted box. */
  view: View
  /** The main canvas width in CSS pixels (to size the box). */
  mainWidth: number
  selection: Selection | null
  onChange: (v: View) => void
}

/**
 * A thin strip with the whole file, under the main waveform. The
 * highlighted box is the part the main view shows. Click or drag on the
 * strip to move the main view there (the box centres on the mouse).
 *
 * It fetches its own peaks once (whole file, one column per device pixel),
 * so it never changes while you scroll or zoom; only the box moves.
 */
export function Overview({ file, view, mainWidth, selection, onChange }: Props) {
  const boxRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const size = useCanvasSize(boxRef)

  const peaks = usePeaks(
    size && size.deviceWidth > 0 ? { start: 0, end: file.frames, columns: Math.min(16384, size.deviceWidth) } : null,
  )

  useEffect(() => {
    const canvas = canvasRef.current
    const ctx = canvas?.getContext('2d')
    if (!canvas || !ctx || !size) return
    if (canvas.width !== size.deviceWidth) canvas.width = size.deviceWidth
    if (canvas.height !== size.deviceHeight) canvas.height = size.deviceHeight
    drawWaveform(ctx, {
      width: size.deviceWidth,
      height: size.deviceHeight,
      dpr: size.dpr,
      view: fitView({ frames: file.frames, width: size.cssWidth, dpr: size.dpr }),
      peaks,
      channels: file.channels,
      frames: file.frames,
      sampleRate: file.sampleRate,
      ruler: false,
      selection,
      theme: readTheme(canvas),
    })
  }, [size, peaks, file, selection])

  // Pointer → frame: the strip shows the whole file over its width.
  const moveTo = (clientX: number, el: HTMLElement) => {
    const r = el.getBoundingClientRect()
    const frame = ((clientX - r.left) / r.width) * file.frames
    onChange(centerOn(view, frame, { frames: file.frames, width: mainWidth, dpr: size?.dpr ?? 1 }))
  }

  const left = (view.start / file.frames) * 100
  const width = ((mainWidth * view.framesPerPx) / file.frames) * 100

  return (
    <div
      className="overview"
      ref={boxRef}
      onPointerDown={(e) => {
        // Capture: the drag keeps working when the mouse leaves the strip.
        e.currentTarget.setPointerCapture(e.pointerId)
        moveTo(e.clientX, e.currentTarget)
      }}
      onPointerMove={(e) => {
        if (e.currentTarget.hasPointerCapture(e.pointerId)) moveTo(e.clientX, e.currentTarget)
      }}
    >
      <canvas ref={canvasRef} aria-hidden="true" />
      <div className="overview__box" style={{ left: `${left}%`, width: `max(${width}%, 3px)` }} />
    </div>
  )
}
