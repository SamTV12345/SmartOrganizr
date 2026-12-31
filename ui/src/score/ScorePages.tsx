import { useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import type { OpenSheetMusicDisplay } from "opensheetmusicdisplay"
import { type DrawnNote, findDrawnNotes, markNotes } from "./drawnNotes"
import { prepareScore } from "./drawScore"
import { fillPages, zoomFor } from "./pageLayout"

type Props = {
    musicXml: string
    /** Pages to show, side by side; the first page is 1. */
    pages: number[]
    /** Size of one page. The music is laid out for it, so nothing has to be scaled down. */
    width: number
    height: number
    /** Of the notes, compared to what suits the size of the page. */
    scale: number
    onPageCount: (count: number) => void
    /** Notes that sound right now, by their position in the MusicXML. */
    playing: number[]
    /** Says on which page the music has arrived. */
    onPlayingPage: (page: number) => void
}

const GAP = 8

/** Read notes, laid out page by page for the screen. */
export const ScorePages = ({ musicXml, pages, width, height, scale, onPageCount, playing, onPlayingPage }: Props) => {
    const { t } = useTranslation()
    const container = useRef<HTMLDivElement>(null)
    const [display, setDisplay] = useState<OpenSheetMusicDisplay>()
    const [failed, setFailed] = useState(false)
    const [notes, setNotes] = useState<(DrawnNote | undefined)[]>([])

    useEffect(() => {
        const element = container.current
        if (!element) return
        let cancelled = false
        setFailed(false)
        prepareScore(element, musicXml, 3).then(
            (prepared) => {
                if (cancelled) return
                fillPages(prepared)
                setDisplay(prepared)
            },
            () => !cancelled && setFailed(true),
        )
        return () => {
            cancelled = true
            setDisplay(undefined)
            element.replaceChildren()
        }
    }, [musicXml])

    const reportPageCount = useRef(onPageCount)
    reportPageCount.current = onPageCount
    useEffect(() => {
        if (!display || width <= 0 || height <= 0) return
        try {
            display.Zoom = zoomFor(width, height) * scale
            display.setCustomPageFormat(width, height)
            display.render()
            const count = display.GraphicSheet.MusicPages.length
            setNotes(findDrawnNotes(display, musicXml))
            reportPageCount.current(Math.max(count, 1))
        } catch (error) {
            console.error(error)
            setFailed(true)
        }
    }, [display, musicXml, width, height, scale])

    // All pages are drawn at once; turning a page only shows another one.
    const shown = pages.join()
    useEffect(() => {
        const visible = shown.split(",").map(Number)
        Array.from(container.current?.children ?? []).forEach((child, index) => {
            const place = visible.indexOf(index + 1)
            Object.assign((child as HTMLElement).style, {
                display: place < 0 ? "none" : "block",
                position: "absolute",
                top: "0",
                left: `${place * (width + GAP)}px`,
                width: `${width}px`,
                height: `${height}px`,
                background: "white",
            })
        })
    }, [shown, notes, width, height])

    useEffect(() => markNotes(notes, playing, "score-playing"), [notes, playing])
    const playingPage = playing.length > 0 ? notes[playing[0]]?.page : undefined
    const turnTo = useRef(onPlayingPage)
    turnTo.current = onPlayingPage
    useEffect(() => {
        if (playingPage) turnTo.current(playingPage)
    }, [playingPage])

    if (failed) return <p role="alert" className="text-lg">{t("noteScore.drawFailed")}</p>
    return (
        <div className="relative" style={{ width: pages.length * width + (pages.length - 1) * GAP, height }} role="img" aria-label={t("noteScore.title")}>
            {/* The library measures this element, so it has to be as wide as one page. */}
            <div ref={container} style={{ width }} />
        </div>
    )
}
