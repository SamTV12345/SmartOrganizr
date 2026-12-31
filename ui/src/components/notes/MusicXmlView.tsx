import { useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import type { OpenSheetMusicDisplay } from "opensheetmusicdisplay"

const zoomFor = (width: number) => (width < 640 ? 0.6 : 0.85)

/** Draws MusicXML as sheet music that fits the available width. */
export const MusicXmlView = ({ musicXml, label }: { musicXml: string; label: string }) => {
  const { t } = useTranslation()
  const container = useRef<HTMLDivElement>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    const element = container.current
    if (!element) return
    let cancelled = false
    let display: OpenSheetMusicDisplay | undefined
    let drawnWidth = 0

    const draw = () => {
      if (!display || element.clientWidth === drawnWidth) return
      drawnWidth = element.clientWidth
      display.Zoom = zoomFor(drawnWidth)
      display.render()
    }
    const load = async () => {
      setFailed(false)
      // Large, so only loaded when there are notes to draw.
      const { OpenSheetMusicDisplay } = await import("opensheetmusicdisplay")
      if (cancelled) return
      const osmd = new OpenSheetMusicDisplay(element, {
        autoResize: false,
        backend: "svg",
        drawTitle: false,
        drawPartNames: false,
        drawingParameters: "default",
      })
      // The card around it has margins already.
      const rules = osmd.EngravingRules
      rules.PageLeftMargin = rules.PageRightMargin = rules.PageTopMargin = rules.PageBottomMargin = 1
      await osmd.load(musicXml)
      if (cancelled) return
      display = osmd
      draw()
    }
    load().catch(() => !cancelled && setFailed(true))

    const observer = new ResizeObserver(() => draw())
    observer.observe(element)
    return () => {
      cancelled = true
      observer.disconnect()
      element.replaceChildren()
    }
  }, [musicXml])

  return (
    <>
      {failed && <p role="alert" className="text-destructive text-sm">{t("noteScore.drawFailed")}</p>}
      {/* Black on white in dark mode too, like the paper. */}
      <div className={failed ? "hidden" : "overflow-hidden rounded-lg border bg-white p-2 sm:p-4"}>
        <div ref={container} role="img" aria-label={label} />
      </div>
    </>
  )
}
