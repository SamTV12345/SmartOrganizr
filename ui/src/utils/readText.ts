import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import { resizeToJpeg } from "@/src/utils/ImageUtils"
import { segmentsOf } from "@/src/scoreSplit/suggestParts"

/** A line of text on a photo. Places and sizes are parts of the width and height of the photo. */
export interface TextLine {
    text: string
    /** 0 to 1 */
    confidence: number
    x: number
    y: number
    width: number
    height: number
}

/** The server looks at 1280 pixels; more only helps with small print. */
const MAX_EDGE = 2400

/** Reads in the browser: less exact, but it works without network. */
const readHere = async (photo: Blob): Promise<TextLine[]> => {
    const { openTextReader } = await import("@/src/scoreSplit/ocr")
    const bitmap = await createImageBitmap(photo)
    const canvas = document.createElement("canvas")
    canvas.width = bitmap.width
    canvas.height = bitmap.height
    canvas.getContext("2d")!.drawImage(bitmap, 0, 0)
    bitmap.close()
    const reader = await openTextReader()
    try {
        const words = await reader.read(canvas)
        return segmentsOf(
            words.map((word) => ({
                ...word,
                x: word.x / canvas.width,
                y: word.y / canvas.height,
                width: word.width / canvas.width,
                height: word.height / canvas.height,
            })),
        ).map((segment) => ({ ...segment, confidence: 0.6 }))
    } finally {
        reader.close()
    }
}

const statusOf = (error: unknown) => (error as { response?: { status?: number } }).response?.status

/** Reads the printed text on a photo, on our own server or, if that is not possible, in the browser. */
export const readTextLines = async (photo: Blob): Promise<TextLine[]> => {
    const small = await resizeToJpeg(photo, MAX_EDGE, 0.88)
    if (navigator.onLine) {
        const form = new FormData()
        form.append("file", small, "photo.jpg")
        try {
            return (await axios.post<{ lines: TextLine[] }>(`${apiURL}/v1/text`, form)).data.lines
        } catch (error) {
            // Without its networks (503) or out of reach the server cannot help; other problems are real.
            const status = statusOf(error)
            if (status !== undefined && status !== 503) throw error
        }
    }
    return readHere(small)
}
