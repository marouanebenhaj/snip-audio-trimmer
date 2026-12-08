import { useEffect, useState, type RefObject } from 'react'

/** An element's size in CSS pixels and in device pixels. */
export interface CanvasSize {
  cssWidth: number
  cssHeight: number
  /** Bitmap size for a canvas filling the element: one unit = one screen pixel. */
  deviceWidth: number
  deviceHeight: number
  dpr: number
}

/**
 * Watches an element's size with a ResizeObserver, in CSS and device
 * pixels. Returns null until the first measurement.
 *
 * Why device pixels: at 150 % Windows scaling a 1000-CSS-px canvas covers
 * 1500 screen pixels. A 1000-px bitmap would be stretched (blurry); a
 * 1500-px one is drawn 1:1. We ask the browser for the exact
 * device-pixel size ('device-pixel-content-box', supported by WebView2),
 * which also fires when the window moves to a monitor with a different
 * scaling; CSS size × devicePixelRatio is the fallback.
 */
export function useCanvasSize(ref: RefObject<HTMLElement | null>): CanvasSize | null {
  const [size, setSize] = useState<CanvasSize | null>(null)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    const observer = new ResizeObserver(([entry]) => {
      const dpr = window.devicePixelRatio || 1
      const cssWidth = entry.contentRect.width
      const cssHeight = entry.contentRect.height
      const device = entry.devicePixelContentBoxSize?.[0]
      const deviceWidth = device ? device.inlineSize : Math.round(cssWidth * dpr)
      const deviceHeight = device ? device.blockSize : Math.round(cssHeight * dpr)
      setSize((prev) =>
        prev &&
        prev.cssWidth === cssWidth &&
        prev.cssHeight === cssHeight &&
        prev.deviceWidth === deviceWidth &&
        prev.deviceHeight === deviceHeight &&
        prev.dpr === dpr
          ? prev // same size: keep the old object, so nothing re-renders
          : { cssWidth, cssHeight, deviceWidth, deviceHeight, dpr },
      )
    })
    try {
      observer.observe(el, { box: 'device-pixel-content-box' })
    } catch {
      observer.observe(el) // older engines: CSS size × dpr
    }
    return () => observer.disconnect()
  }, [ref])

  return size
}
