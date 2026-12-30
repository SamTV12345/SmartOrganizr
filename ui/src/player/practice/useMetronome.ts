import { useCallback, useEffect, useRef, useState } from "react"
import { apiFetch } from "@/src/api/client"
import { flushTempos, loadTempo, queueTempo, type FetchTempo, type PutTempo } from "@/src/offline/noteTempoStore"
import { Metronome } from "./metronome"
import { DEFAULT_TEMPO, type Tempo } from "./tempo"

const SAVE_DELAY_MS = 800

export const fetchTempoRemote: FetchTempo = async (key) => {
    const { data, error } = await apiFetch.GET("/v1/note-tempo", { params: { query: { key } } })
    if (error || !data) throw new Error("tempo unavailable")
    return data.tempo
}

const putTempoRemote: PutTempo = async (key, tempo) => {
    const { response } = await apiFetch.PUT("/v1/note-tempo", { body: { key, ...tempo } })
    if (!response.ok) throw new Error(`status ${response.status}`)
}

/** "local": kept on this device and sent later. "failed": not even that worked. */
export type SaveState = "ok" | "local" | "failed"

/** Metronome of the player: runs across page turns, tempo saved per piece. */
export const useMetronome = (pdfKey: string | undefined, muted: boolean) => {
    const [engine] = useState(() => new Metronome())
    const [tempo, setTempo] = useState<Tempo>(DEFAULT_TEMPO)
    const [running, setRunning] = useState(false)
    const [unavailable, setUnavailable] = useState(false)
    const [saveState, setSaveState] = useState<SaveState>("ok")
    const saveTimer = useRef(0)
    /** A change by hand must not be overwritten by a slow server answer. */
    const changed = useRef(false)

    useEffect(
        () => () => {
            engine.dispose()
            setRunning(false)
        },
        [engine],
    )
    useEffect(() => engine.setTempo(tempo), [engine, tempo])
    useEffect(() => engine.setMuted(muted), [engine, muted])

    useEffect(() => {
        const flush = () => {
            flushTempos(putTempoRemote).then(
                (complete) => setSaveState(complete ? "ok" : "local"),
                () => undefined,
            )
        }
        flush()
        window.addEventListener("online", flush)
        return () => {
            window.removeEventListener("online", flush)
            window.clearTimeout(saveTimer.current)
            flush()
        }
    }, [])

    useEffect(() => {
        changed.current = false
        if (!pdfKey) return
        let cancelled = false
        loadTempo(pdfKey, fetchTempoRemote).then(
            (saved) => {
                if (saved && !cancelled && !changed.current) setTempo(saved)
            },
            () => undefined,
        )
        return () => {
            cancelled = true
        }
    }, [pdfKey])

    const changeTempo = useCallback(
        (next: Tempo) => {
            setTempo(next)
            if (!pdfKey) return
            changed.current = true
            // Kept locally at once; the server only gets the value it settles on.
            const queued = queueTempo(pdfKey, next)
            queued.catch(() => setSaveState("failed"))
            window.clearTimeout(saveTimer.current)
            saveTimer.current = window.setTimeout(() => {
                queued
                    .then(() => flushTempos(putTempoRemote))
                    .then((complete) => setSaveState(complete ? "ok" : "local"))
                    .catch(() => setSaveState("failed"))
            }, SAVE_DELAY_MS)
        },
        [pdfKey],
    )

    const toggle = useCallback(() => {
        if (running) {
            engine.stop()
            setRunning(false)
            return
        }
        try {
            engine.start()
            setRunning(true)
            setUnavailable(false)
        } catch {
            setUnavailable(true)
        }
    }, [engine, running])

    return { engine, tempo, changeTempo, running, toggle, unavailable, saveState, canSave: !!pdfKey }
}
