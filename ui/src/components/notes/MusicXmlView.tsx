import { useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import type { OpenSheetMusicDisplay } from "opensheetmusicdisplay"
import { prepareScore } from "@/src/score/drawScore"
import { type DrawnNote, findDrawnNotes, markNotes, nearestNote } from "@/src/score/drawnNotes"

type Props = {
  musicXml: string
  label: string
  /** Notes that sound right now, by their position in the MusicXML. */
  playing?: number[]
  selected?: number
  onPick?: (index: number) => void
}

const NONE: number[] = []
const zoomFor = (width: number) => (width < 640 ? 0.6 : 0.85)

/** Space kept free above and below: headers and the tools for correcting cover the edges. */
const EDGE_TOP = 80
const EDGE_BOTTOM = 280

const keepInView = (note: DrawnNote | undefined) => {
  const box = note?.element.getBoundingClientRect()
  if (!box || (box.top > EDGE_TOP && box.bottom < window.innerHeight - EDGE_BOTTOM)) return
  note?.element.scrollIntoView({ block: "center", behavior: "smooth" })
}

/** Draws MusicXML as sheet music that fits the available width. */
export const MusicXmlView = ({ musicXml, label, playing = NONE, selected, onPick }: Props) => {
  const { t } = useTranslation()
  const container = useRef<HTMLDivElement>(null)
  const [failed, setFailed] = useState(false)
  const [notes, setNotes] = useState<(DrawnNote | undefined)[]>([])

  useEffect(() => {
    const element = container.current
    if (!element) return
    let cancelled = false
    let display: OpenSheetMusicDisplay | undefined
    let drawnWidth = 0
    // The new version is drawn unseen, so the old one stays until it is ready.
    const sheet = document.createElement("div")
    sheet.style.cssText = "position:absolute;inset-inline:0;top:0;visibility:hidden"
    element.append(sheet)

    const draw = () => {
      if (!display || element.clientWidth === drawnWidth) return
      drawnWidth = element.clientWidth
      display.Zoom = zoomFor(drawnWidth)
      display.render()
      setNotes(findDrawnNotes(display, musicXml))
    }
    const load = async () => {
      const prepared = await prepareScore(sheet, musicXml)
      if (cancelled) return
      display = prepared
      draw()
      element.replaceChildren(sheet)
      sheet.style.cssText = ""
      setFailed(false)
    }
    load().catch((error) => {
      console.error(error)
      if (!cancelled) setFailed(true)
    })

    const observer = new ResizeObserver(() => draw())
    observer.observe(element)
    return () => {
      cancelled = true
      observer.disconnect()
      // Once it is shown, the next version replaces it.
      if (sheet.style.visibility === "hidden") sheet.remove()
    }
  }, [musicXml])

  useEffect(() => {
    markNotes(notes, playing, "score-playing")
    if (playing.length > 0) keepInView(notes[playing[0]])
  }, [notes, playing])
  useEffect(() => {
    markNotes(notes, selected === undefined ? [] : [selected], "score-selected")
    if (selected !== undefined) keepInView(notes[selected])
  }, [notes, selected])

  const pick = (x: number, y: number) => {
    const index = nearestNote(notes, x, y)
    if (index !== undefined) onPick?.(index)
  }

  return (
    <>
      {failed && <p role="alert" className="text-destructive text-sm">{t("noteScore.drawFailed")}</p>}
      {/* Black on white in dark mode too, like the paper. */}
      <div className={failed ? "hidden" : "overflow-hidden rounded-lg border bg-white p-2 sm:p-4"}>
        <div
          ref={container}
          role="img"
          aria-label={label}
          className={onPick ? "relative cursor-pointer" : "relative"}
          onClick={onPick && ((e) => pick(e.clientX, e.clientY))}
        />
      </div>
    </>
  )
}
