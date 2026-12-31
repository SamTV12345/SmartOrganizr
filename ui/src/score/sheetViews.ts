import { apiFetch } from "@/src/api/client"
import type { Schemas } from "@/src/api/types"
import { type FetchSetting, sheetSettings } from "@/src/offline/sheetSettings"
import type { ScoreTransposition } from "./transpose"

/** How a player wants to see the read notes of a sheet, the same on every device. */
export interface SheetView extends ScoreTransposition {
    /** Instead of the PDF, where there are both. */
    readNotes: boolean
}

const views = sheetSettings<SheetView>("sheetView:")

const fetchViewRemote: FetchSetting<SheetView> = async (key) => {
    const { data, error } = await apiFetch.GET("/v1/sheet-view", { params: { query: { key } } })
    if (error || !data) throw new Error("view unavailable")
    return data.view
}

const flushViews = () =>
    views.flush(async (key, view) => {
        const { response } = await apiFetch.PUT("/v1/sheet-view", { body: { key, ...view } satisfies Schemas["dto.SheetViewPutDto"] })
        if (!response.ok) throw new Error(`status ${response.status}`)
    })

// Transpositions used to be kept only in the browser. Each moves to the server when its sheet is opened.
const oldKey = (sheetKey: string) => `smartorganizr.score.transposition.${sheetKey}`

const takeOldView = (sheetKey: string): SheetView | undefined => {
    try {
        const saved = window.localStorage.getItem(oldKey(sheetKey))
        window.localStorage.removeItem(oldKey(sheetKey))
        const { from, to, octave } = JSON.parse(saved ?? "null") ?? {}
        return from && to ? { from, to, octave: octave ?? 0, readNotes: true } : undefined
    } catch {
        return undefined
    }
}

/** What was chosen for a sheet on any device; undefined if nothing was. */
export const loadView = async (sheetKey: string, fetchRemote = fetchViewRemote): Promise<SheetView | undefined> => {
    const view = await views.load(sheetKey, fetchRemote)
    const old = takeOldView(sheetKey)
    if (view || !old) return view
    await saveView(sheetKey, old)
    return old
}

/** Kept on this device at once and sent as soon as there is a network. */
export const saveView = async (sheetKey: string, view: SheetView): Promise<void> => {
    await views.queue(sheetKey, view)
    void sendViews()
}

export const sendViews = () => flushViews().catch(() => false)
