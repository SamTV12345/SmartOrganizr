import { useCallback, useEffect, useRef, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { http as axios } from "@/src/api/client"
import { notesUrl } from "@/src/player/notePdf"

const SAVE_DELAY_MS = 600

export type DraftState = "unchanged" | "saving" | "saved" | "failed"

/** Corrections of the notes of a sheet (see notePdf.ts): shown at once, saved shortly after, one after the other. */
export const useScoreDraft = (sheetKey: string, saved: string) => {
    const queryClient = useQueryClient()
    const [draft, setDraft] = useState<string>()
    const [history, setHistory] = useState<string[]>([])
    const [state, setState] = useState<DraftState>("unchanged")
    /** Not yet on the server. */
    const waiting = useRef<string | undefined>(undefined)
    const timer = useRef(0)
    const queue = useRef<Promise<void>>(Promise.resolve())
    const musicXml = draft ?? saved

    const save = useCallback(() => {
        window.clearTimeout(timer.current)
        queue.current = queue.current.then(async () => {
            const next = waiting.current
            if (next === undefined) return
            try {
                await axios.put(notesUrl(sheetKey), { musicXml: next })
            } catch {
                setState("failed")
                return
            }
            queryClient.setQueryData(["note-score", sheetKey], (score: object | undefined) => score && { ...score, musicXml: next })
            queryClient.setQueryData(["note-score-xml", sheetKey], next)
            // Something newer may have come up in the meantime; it is saved next.
            if (waiting.current !== next) return
            waiting.current = undefined
            setDraft(undefined)
            setState("saved")
        })
    }, [sheetKey, queryClient])

    const show = (next: string) => {
        waiting.current = next
        setDraft(next)
        setState("saving")
        window.clearTimeout(timer.current)
        timer.current = window.setTimeout(save, SAVE_DELAY_MS)
    }
    const change = (next: string) => {
        if (next === musicXml) return
        setHistory((h) => [...h.slice(-49), musicXml])
        show(next)
    }
    const undo = () => {
        const last = history[history.length - 1]
        if (last === undefined) return
        setHistory((h) => h.slice(0, -1))
        show(last)
    }

    // Leaving the page saves at once; closing the browser asks first.
    useEffect(() => {
        const onUnload = (e: BeforeUnloadEvent) => {
            if (waiting.current !== undefined) e.preventDefault()
        }
        window.addEventListener("beforeunload", onUnload)
        return () => {
            window.removeEventListener("beforeunload", onUnload)
            save()
        }
    }, [save])

    return { musicXml, change, undo, canUndo: history.length > 0, state, retry: save }
}
