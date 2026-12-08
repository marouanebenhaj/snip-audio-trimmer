import { useEffect, useRef, useState } from 'react'
import type { FileInfo } from '../hooks/useAudioFile'
import { useCanvasSize } from '../hooks/useCanvasSize'
import { usePeaks, type PeaksRequest } from '../hooks/usePeaks'
import { drawWaveform, readTheme } from '../lib/drawWaveform'
import { formatDuration } from '../lib/format'
import {
  clampView,
  fitView,
  frameAt,
  maxFramesPerPx,
  minFramesPerPx,
  scrollBy,
  visibleRange,
  wheelPixels,
  wheelZoomFactor,
  zoomAt,
  type View,
  type Viewport,
} from '../lib/view'
import { FitIcon, ZoomInIcon, ZoomOutIcon } from './Icons'
import { Overview } from './Overview'

/** Go caps one request at 16 384 columns (maxWaveformColumns in app.go). */
const MAX_COLUMNS = 16384

interface Props {
  file: FileInfo
}

/**
 * The waveform of the open file: a toolbar, the main canvas (time ruler +
 * one lane per channel) and the overview strip.
 *
 * Mount it with key={file path} so a new file starts with a fresh view,
 * fresh peaks and no answers from the previous file.
 *
 * Data flow: the view (start frame + zoom) is state. From it and the
 * canvas size we derive a peaks request; usePeaks fetches it from Go; an
 * effect redraws the canvas whenever the view, the size or the peaks
 * change. Wheel = scroll, Ctrl + wheel (or a touchpad pinch) = zoom at the
 * mouse. Dragging on the waveform is left free for selection (Feature 4).
 */
export function Waveform({ file }: Props) {
  const boxRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const size = useCanvasSize(boxRef)

  // null = "fit the whole file". Stored unclamped; clamped on every render
  // below, so a window resize never leaves the view outside the file.
  const [userView, setUserView] = useState<View | null>(null)
  const [hoverX, setHoverX] = useState<number | null>(null)

  const vp: Viewport | null = size ? { frames: file.frames, width: size.cssWidth, dpr: size.dpr } : null
  const view = vp ? (userView ? clampView(userView, vp) : fitView(vp)) : null

  // What Go should send: the visible frames, one column per device pixel.
  let req: PeaksRequest | null = null
  if (view && vp && size && size.deviceWidth > 0) {
    const { start, end } = visibleRange(view, vp)
    if (end > start) req = { start, end, columns: Math.min(MAX_COLUMNS, size.deviceWidth) }
  }
  const peaks = usePeaks(req)

  // Redraw. Runs after every render that changed what's on screen.
  useEffect(() => {
    const canvas = canvasRef.current
    const ctx = canvas?.getContext('2d')
    if (!canvas || !ctx || !size || !view) return
    // Setting width/height clears the canvas and reallocates the bitmap,
    // so only do it when the size really changed.
    if (canvas.width !== size.deviceWidth) canvas.width = size.deviceWidth
    if (canvas.height !== size.deviceHeight) canvas.height = size.deviceHeight
    drawWaveform(ctx, {
      width: size.deviceWidth,
      height: size.deviceHeight,
      dpr: size.dpr,
      view,
      peaks,
      channels: file.channels,
      frames: file.frames,
      sampleRate: file.sampleRate,
      ruler: true,
      theme: readTheme(canvas),
    })
  }, [size, view, peaks, file])

  // The wheel handler is registered once, so it reads the viewport from a
  // ref (kept current after each render) and updates the view with a
  // function of the previous one: several wheel events between two
  // renders then add up instead of overwriting each other.
  const vpRef = useRef(vp)
  useEffect(() => {
    vpRef.current = vp
  })
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const onWheel = (e: WheelEvent) => {
      const vp = vpRef.current
      if (!vp) return
      e.preventDefault() // no page scrolling / browser zoom
      const x = e.clientX - canvas.getBoundingClientRect().left
      setUserView((prev) => {
        const base = prev ? clampView(prev, vp) : fitView(vp)
        if (e.ctrlKey) {
          return zoomAt(base, wheelZoomFactor(wheelPixels(e.deltaY, e.deltaMode, vp.width)), x, vp)
        }
        // Plain wheel scrolls in time; Shift + wheel and touchpad swipes
        // arrive as deltaX. Use whichever axis moved more.
        const delta = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY
        return scrollBy(base, wheelPixels(delta, e.deltaMode, vp.width), vp)
      })
    }
    // passive: false, or the browser ignores preventDefault (React's
    // onWheel prop is passive, which is why this is a native listener).
    canvas.addEventListener('wheel', onWheel, { passive: false })
    return () => canvas.removeEventListener('wheel', onWheel)
  }, [])

  const zoomCenter = (factor: number) => {
    if (vp && view) setUserView(zoomAt(view, factor, vp.width / 2, vp))
  }
  const ms = (frame: number) => (frame / file.sampleRate) * 1000
  const range = view && vp ? visibleRange(view, vp) : null
  const canZoomIn = !!(view && vp && view.framesPerPx > minFramesPerPx(vp) * 1.0001)
  const canZoomOut = !!(view && vp && view.framesPerPx < maxFramesPerPx(vp) * 0.9999)

  return (
    <section className="wave" aria-label="Waveform">
      <div className="wave__toolbar">
        <div className="wave__buttons">
          <button
            type="button"
            className="icon-btn"
            onClick={() => zoomCenter(0.5)}
            disabled={!canZoomOut}
            title="Zoom out (Ctrl + wheel down)"
            aria-label="Zoom out"
          >
            <ZoomOutIcon size={18} />
          </button>
          <button
            type="button"
            className="icon-btn"
            onClick={() => zoomCenter(2)}
            disabled={!canZoomIn}
            title="Zoom in (Ctrl + wheel up)"
            aria-label="Zoom in"
          >
            <ZoomInIcon size={18} />
          </button>
          <button
            type="button"
            className="icon-btn"
            onClick={() => setUserView(null)}
            disabled={!canZoomOut}
            title="Show the whole file"
            aria-label="Show the whole file"
          >
            <FitIcon size={18} />
          </button>
        </div>
        <div className="wave__readout">
          {range && (
            <span title="Visible part of the file">
              {formatDuration(ms(range.start))} – {formatDuration(ms(range.end))}
            </span>
          )}
          {view && hoverX !== null && (
            <span className="wave__cursor" title="Time under the mouse">
              {formatDuration(ms(frameAt(view, hoverX)))}
            </span>
          )}
        </div>
      </div>

      <div className="wave__canvas" ref={boxRef}>
        <canvas
          ref={canvasRef}
          role="img"
          aria-label={`Waveform of ${file.name}`}
          onMouseMove={(e) => setHoverX(e.clientX - e.currentTarget.getBoundingClientRect().left)}
          onMouseLeave={() => setHoverX(null)}
        />
      </div>

      {view && vp && <Overview file={file} view={view} mainWidth={vp.width} onChange={setUserView} />}
    </section>
  )
}
