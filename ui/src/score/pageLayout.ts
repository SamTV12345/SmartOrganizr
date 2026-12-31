import type { GraphicalMusicPage, OpenSheetMusicDisplay } from "opensheetmusicdisplay"

// How read notes fill a screen: a page looks like a printed A4 sheet, whatever the screen
// is. A tall tablet shows a whole sheet, two fit side by side on one held sideways, and a
// phone shows as many staves in a readable size as there is room for.

/** Size of an A4 sheet at zoom 1, with staves as large as in a printed part. */
const SHEET_WIDTH = 1200
const SHEET_HEIGHT = SHEET_WIDTH * Math.SQRT2
/** Smaller notes cannot be read from a music stand, larger ones waste the screen. */
const MIN_ZOOM = 0.6
const MAX_ZOOM = 1.6

/** The size of the notes for a page of the screen, in pixels. */
export const zoomFor = (width: number, height: number): number =>
    Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, Math.min(width / SHEET_WIDTH, height / SHEET_HEIGHT)))

/** Room between two staves is stretched by no more than this many staff spaces on the last page. */
const MAX_EXTRA_AT_END = 4

/**
 * How far the staves of each page move apart, so that they reach the bottom like on paper.
 * `free` is what is left below the last staff of a page, `staves` how many it has.
 */
export const extraSpace = (pages: { free: number; staves: number }[]): number[] => {
    const fill = pages.map(({ free, staves }) => (staves > 1 ? Math.max(0, free) / (staves - 1) : 0))
    const last = pages.length - 1
    // The music ends somewhere on the last page; there it looks like the page before.
    const usual = last > 0 ? fill[last - 1] : 0
    return fill.map((extra, i) => (i === last ? Math.min(extra, Math.max(usual, MAX_EXTRA_AT_END)) : extra))
}

const systemsOf = (page: GraphicalMusicPage) => page.MusicSystems.map((system) => system.PositionAndShape)

/** From now on every drawing spreads the staves over the height of its pages. */
export const fillPages = (display: OpenSheetMusicDisplay) => {
    const sheet = display.GraphicSheet
    const calculate = sheet.reCalculate.bind(sheet)
    sheet.reCalculate = () => {
        calculate()
        const { PageHeight, PageBottomMargin } = display.EngravingRules
        const extra = extraSpace(
            sheet.MusicPages.map((page) => {
                const systems = systemsOf(page)
                const last = systems.at(-1)
                return { staves: systems.length, free: last ? PageHeight - PageBottomMargin - last.RelativePosition.y - last.BorderBottom : 0 }
            }),
        )
        sheet.MusicPages.forEach((page, i) => {
            systemsOf(page).forEach((system, k) => (system.RelativePosition.y += k * extra[i]))
            page.PositionAndShape.calculateAbsolutePositionsRecursiveWithoutTopelement()
        })
    }
}
