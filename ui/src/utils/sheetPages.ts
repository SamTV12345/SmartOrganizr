import type { PDFDocumentProxy } from "pdfjs-dist"
import { loadPdfjs } from "@/src/player/pdfjs"
import { resizeToJpeg } from "@/src/utils/ImageUtils"

// The server reads sheet music from JPEG pages. Photos are scaled to what it needs, PDFs
// are drawn here, because the browser can do that already.

const MAX_PAGES = 20
// Enough for the smallest notes of a full page; 20 pages stay below the upload limit.
const MAX_EDGE = 3000
const QUALITY = 0.85

export class TooManyPagesError extends Error {}

/** Turns photos and PDFs into one JPEG per page, in order. */
export async function toPages(files: Blob[]): Promise<Blob[]> {
    const pages: Blob[] = []
    const add = async (page: () => Promise<Blob>) => {
        if (pages.length === MAX_PAGES) throw new TooManyPagesError()
        pages.push(await page())
    }
    for (const file of files) {
        if (file.type !== "application/pdf") {
            await add(() => resizeToJpeg(file, MAX_EDGE, QUALITY))
            continue
        }
        const pdfjs = await loadPdfjs()
        const loading = pdfjs.getDocument({ data: await file.arrayBuffer() })
        try {
            const pdf = await loading.promise
            for (let number = 1; number <= pdf.numPages; number++) {
                await add(() => drawPage(pdf, number))
            }
        } finally {
            await loading.destroy()
        }
    }
    return pages
}

/** How many pages a PDF has; a photo is one. */
export const countPages = async (file: Blob) => (file.type === "application/pdf" ? withPdf(file, async (pdf) => pdf.numPages) : 1)

/** The first page as a picture. */
export const firstPageOf = async (file: Blob) => (file.type === "application/pdf" ? withPdf(file, (pdf) => drawPage(pdf, 1)) : file)

async function withPdf<T>(file: Blob, use: (pdf: PDFDocumentProxy) => Promise<T>): Promise<T> {
    const pdfjs = await loadPdfjs()
    const loading = pdfjs.getDocument({ data: await file.arrayBuffer() })
    try {
        return await use(await loading.promise)
    } finally {
        await loading.destroy()
    }
}

/** A photo as it is stored: upright and not larger than reading the notes needs. */
export const toStoredPhoto = (photo: Blob) => resizeToJpeg(photo, MAX_EDGE, QUALITY)

async function drawPage(pdf: PDFDocumentProxy, number: number): Promise<Blob> {
    const page = await pdf.getPage(number)
    const { width, height } = page.getViewport({ scale: 1 })
    const viewport = page.getViewport({ scale: MAX_EDGE / Math.max(width, height) })
    const canvas = document.createElement("canvas")
    canvas.width = Math.round(viewport.width)
    canvas.height = Math.round(viewport.height)
    await page.render({ canvas, viewport }).promise
    return new Promise((resolve, reject) =>
        canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("toBlob failed"))), "image/jpeg", QUALITY),
    )
}
