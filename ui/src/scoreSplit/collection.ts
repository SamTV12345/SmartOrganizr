import type { PDFDocumentProxy, PDFPageProxy } from "pdfjs-dist"
import { loadPdfjs } from "@/src/player/pdfjs"
import { openTextReader, type TextReader } from "./ocr"
import type { PageText, Word } from "./suggestParts"

export const MAX_PAGES = 300

/** The part of the page that is searched for names and shown as its heading. */
const TOP = 0.28
/** Wide enough to read small print. */
const READ_WIDTH = 1700
const HEADING_WIDTH = 900
const THUMB_WIDTH = 150
/** Below this share of dark points a page counts as blank; dust and a page number are fine. */
const BLANK_INK = 0.0015

export interface CollectionPage extends PageText {
    /** Pictures as object URLs. */
    heading: string
    thumb: string
}

/** A PDF with several parts in it. */
export interface Collection {
    pageCount: number
    readPage: (index: number) => Promise<CollectionPage>
    /** A new PDF with some of the pages. */
    extract: (pages: number[]) => Promise<Blob>
    /** One page large enough to read, as object URL. */
    draw: (index: number, width: number) => Promise<string>
    close: () => void
}

export class TooManyPagesError extends Error {}

const canvasOf = (width: number, height: number) => {
    const canvas = document.createElement("canvas")
    canvas.width = Math.round(width)
    canvas.height = Math.round(height)
    return canvas
}

const render = async (page: PDFPageProxy, width: number) => {
    const viewport = page.getViewport({ scale: width / page.getViewport({ scale: 1 }).width })
    const canvas = canvasOf(viewport.width, viewport.height)
    await page.render({ canvas, viewport }).promise
    return canvas
}

/** The upper `share` of a picture, scaled to a width. */
const cutTop = (source: HTMLCanvasElement, share: number, width: number) => {
    const height = source.height * share
    const canvas = canvasOf(width, (height * width) / source.width)
    canvas.getContext("2d")!.drawImage(source, 0, 0, source.width, height, 0, 0, canvas.width, canvas.height)
    return canvas
}

const toUrl = (canvas: HTMLCanvasElement) =>
    new Promise<string>((resolve, reject) =>
        canvas.toBlob((blob) => (blob ? resolve(URL.createObjectURL(blob)) : reject(new Error("toBlob failed"))), "image/jpeg", 0.8),
    )

/** Compares with the paper, which may be grey or yellow on scans; the edges often have shadows. */
export const isBlank = ({ data, width, height }: ImageData): boolean => {
    const light: number[] = []
    for (let y = Math.floor(height * 0.06); y < height * 0.94; y++) {
        for (let x = Math.floor(width * 0.06); x < width * 0.94; x++) light.push(data[4 * (y * width + x) + 1])
    }
    const paper = [...light].sort((a, b) => a - b)[Math.floor(light.length * 0.6)]
    return light.filter((value) => value < paper - 60).length < light.length * BLANK_INK
}

/** Text that is stored in the PDF, as in files from notation programs. */
const storedWords = async (page: PDFPageProxy): Promise<Word[]> => {
    const { width, height, transform } = page.getViewport({ scale: 1 })
    const { items } = await page.getTextContent()
    const words: Word[] = []
    for (const item of items) {
        if (!("str" in item) || !item.str.trim()) continue
        const [a, b, c, d, e, f] = transform
        const x = a * item.transform[4] + c * item.transform[5] + e
        const y = b * item.transform[4] + d * item.transform[5] + f
        const size = item.height || Math.hypot(item.transform[2], item.transform[3])
        const word = { text: item.str.trim(), x: x / width, y: (y - size) / height, width: item.width / width, height: size / height }
        if (word.y >= 0 && word.y < TOP) words.push(word)
    }
    return words
}

/** Notation programs also store music signs as letters; those are no text. */
const isReadable = (words: Word[]) => words.some((word) => /\p{L}{3}/u.test(word.text))

const recognizedWords = async (reader: TextReader, sheet: HTMLCanvasElement): Promise<Word[]> => {
    const top = cutTop(sheet, TOP, sheet.width)
    const words = await reader.read(top)
    return words.map((word) => ({
        text: word.text,
        x: word.x / sheet.width,
        y: word.y / sheet.height,
        width: word.width / sheet.width,
        height: word.height / sheet.height,
    }))
}

export const openCollection = async (file: Blob): Promise<Collection> => {
    const pdfjs = await loadPdfjs()
    const task = pdfjs.getDocument({ data: new Uint8Array(await file.arrayBuffer()) })
    let pdf: PDFDocumentProxy
    try {
        pdf = await task.promise
        if (pdf.numPages > MAX_PAGES) throw new TooManyPagesError()
    } catch (error) {
        void task.destroy()
        throw error
    }
    const urls: string[] = []
    const keep = (url: string) => {
        urls.push(url)
        return url
    }
    // Only opened when a page has no text of its own.
    let reader: Promise<TextReader> | undefined
    return {
        pageCount: pdf.numPages,
        readPage: async (index) => {
            const page = await pdf.getPage(index + 1)
            const sheet = await render(page, READ_WIDTH)
            const thumb = cutTop(sheet, 1, THUMB_WIDTH)
            const small = cutTop(sheet, 1, 400)
            const blank = isBlank(small.getContext("2d")!.getImageData(0, 0, small.width, small.height))
            let words = blank ? [] : await storedWords(page)
            if (!blank && !isReadable(words)) words = await recognizedWords(await (reader ??= openTextReader()), sheet)
            const heading = cutTop(sheet, TOP, HEADING_WIDTH)
            page.cleanup()
            return { words, blank, heading: keep(await toUrl(heading)), thumb: keep(await toUrl(thumb)) }
        },
        extract: async (pages) => new Blob([await pdf.extractPages([{ document: null, includePages: pages }]) as BlobPart], { type: "application/pdf" }),
        draw: async (index, width) => keep(await toUrl(await render(await pdf.getPage(index + 1), width))),
        close: () => {
            void task.destroy()
            void reader?.then((r) => r.close(), () => undefined)
            urls.forEach((url) => URL.revokeObjectURL(url))
        },
    }
}
