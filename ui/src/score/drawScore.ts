import type { OpenSheetMusicDisplay } from "opensheetmusicdisplay"

const loadLibrary = () => import("opensheetmusicdisplay")

/** Fetches the drawing library once, so the service worker keeps it for use without network. */
export const warmScoreDrawing = async (): Promise<void> => void (await loadLibrary())

/**
 * Prepares MusicXML for drawing into an element; call `render()` on the result.
 * The library is large, so it is only loaded when there are notes to draw.
 */
export const prepareScore = async (element: HTMLElement, musicXml: string, margin = 1): Promise<OpenSheetMusicDisplay> => {
    const { OpenSheetMusicDisplay } = await loadLibrary()
    const display = new OpenSheetMusicDisplay(element, {
        autoResize: false,
        backend: "svg",
        drawTitle: false,
        drawPartNames: false,
        drawingParameters: "default",
    })
    const rules = display.EngravingRules
    rules.PageLeftMargin = rules.PageRightMargin = rules.PageTopMargin = rules.PageBottomMargin = margin
    await display.load(musicXml)
    return display
}
