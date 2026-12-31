import { useQueryClient } from "@tanstack/react-query"
import { http as axios, parentDecksQueryKey } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import type { NoteItem } from "@/src/models/NoteItem"
import { refreshOfflinePdfIfSaved } from "@/src/offline/offlineSheetMusic"
import { downloadPdfBlob } from "@/src/player/notePdf"
import { toStoredPhoto } from "@/src/utils/sheetPages"

const url = (noteId: string) => `${apiURL}/v1/elements/notes/${noteId}/pages`

/** Puts photos and PDFs behind the pages of a piece, or in their place. */
export const uploadPages = async (noteId: string, files: Blob[], replace = false): Promise<NoteItem> => {
    const form = new FormData()
    for (const file of files) {
        const isPdf = file.type === "application/pdf"
        form.append("files", isPdf ? file : await toStoredPhoto(file), isPdf ? "sheet.pdf" : "photo.jpg")
    }
    return (await axios.post<NoteItem>(`${url(noteId)}${replace ? "?replace=true" : ""}`, form)).data
}

/** Keeps the given pages, counted from 1, in the given order. */
export const orderPages = async (noteId: string, order: number[]): Promise<NoteItem> => (await axios.put<NoteItem>(url(noteId), { order })).data

const PROBLEMS: Record<number, string> = { 413: "sheetPages.tooLarge", 415: "sheetPages.unsupported", 422: "sheetPages.broken" }

/** What went wrong with an upload, as a key of the translations. */
export const pagesProblem = (error: unknown): string => PROBLEMS[(error as { response?: { status?: number } }).response?.status ?? 0] ?? "sheetPages.failed"

/** Whatever shows the pages of a piece loads them again, also the copy saved for playing offline. */
export const usePagesChanged = () => {
    const queryClient = useQueryClient()
    return async (noteId: string) => {
        await refreshOfflinePdfIfSaved(noteId, downloadPdfBlob).catch(() => undefined)
        await Promise.all([
            queryClient.invalidateQueries({ queryKey: parentDecksQueryKey }),
            queryClient.invalidateQueries({ queryKey: ["get", "/v1/elements/notes/{noteId}"] }),
        ])
    }
}
