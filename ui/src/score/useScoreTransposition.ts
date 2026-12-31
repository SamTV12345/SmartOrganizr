import { useCallback, useMemo, useState } from "react"
import { NO_TRANSPOSITION, type ScoreTransposition } from "./transpose"

const storageKey = (noteId: string) => `smartorganizr.score.transposition.${noteId}`

const read = (noteId: string | undefined): ScoreTransposition => {
    try {
        const saved = noteId && window.localStorage.getItem(storageKey(noteId))
        return saved ? { ...NO_TRANSPOSITION, ...JSON.parse(saved) } : NO_TRANSPOSITION
    } catch {
        return NO_TRANSPOSITION
    }
}

/** The transposition of a piece, remembered on this device. */
export const useScoreTransposition = (noteId: string | undefined) => {
    const [state, setState] = useState(() => ({ noteId, value: read(noteId) }))
    const current = useMemo(() => (state.noteId === noteId ? state.value : read(noteId)), [state, noteId])

    const change = useCallback(
        (value: ScoreTransposition) => {
            setState({ noteId, value })
            try {
                if (noteId) window.localStorage.setItem(storageKey(noteId), JSON.stringify(value))
            } catch {
                /* private mode: applies until the page is left */
            }
        },
        [noteId],
    )
    return [current, change] as const
}
