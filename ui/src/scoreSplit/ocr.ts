import type { Word } from "./suggestParts"

// Our own copy of the recognition, see rsbuild.config.ts. Nothing leaves the browser.
const BASE = "/ui/ocr"

type RecognizedWord = { text: string; bbox: { x0: number; y0: number; x1: number; y1: number }; confidence: number }

export interface TextReader {
    /** Reads the words of a picture; places in pixels. */
    read: (picture: HTMLCanvasElement) => Promise<Word[]>
    close: () => void
}

const MIN_CONFIDENCE = 30

/** German also covers English and Italian names: the letters are the same. */
export const openTextReader = async (): Promise<TextReader> => {
    const { createWorker, PSM } = await import("tesseract.js")
    const worker = await createWorker("deu", 1, {
        workerPath: `${BASE}/worker.min.js`,
        corePath: `${BASE}/tesseract-core-simd-lstm.wasm.js`,
        langPath: BASE,
        workerBlobURL: false,
        // Kept by the browser anyway; a second copy could go stale.
        cacheMethod: "none",
    })
    // An A4 page drawn 1700 pixels wide has about 200 dpi.
    // Headings stand anywhere on the sheet, between staves that are no text.
    await worker.setParameters({ tessedit_pageseg_mode: PSM.SPARSE_TEXT, user_defined_dpi: "200" })
    return {
        read: async (picture) => {
            const { data } = await worker.recognize(picture, {}, { blocks: true })
            const words = (data.blocks ?? []).flatMap((block) => block.paragraphs.flatMap((p) => p.lines.flatMap((line) => line.words as RecognizedWord[])))
            return words
                .filter((word) => word.confidence >= MIN_CONFIDENCE && word.text.trim())
                .map(({ text, bbox }) => ({ text: text.trim(), x: bbox.x0, y: bbox.y0, width: bbox.x1 - bbox.x0, height: bbox.y1 - bbox.y0 }))
        },
        close: () => void worker.terminate(),
    }
}
