import { useCallback, useEffect, useState } from "react"
import { Metronome } from "./metronome"
import { useSavedTempo } from "./useSavedTempo"

/** Metronome of the player: runs across page turns, tempo saved per piece. */
export const useMetronome = (pdfKey: string | undefined, muted: boolean, printedBpm?: number) => {
    const [engine] = useState(() => new Metronome())
    const { tempo, changeTempo, saveState, canSave } = useSavedTempo(pdfKey, printedBpm)
    const [running, setRunning] = useState(false)
    const [unavailable, setUnavailable] = useState(false)

    useEffect(
        () => () => {
            engine.dispose()
            setRunning(false)
        },
        [engine],
    )
    useEffect(() => engine.setTempo(tempo), [engine, tempo])
    useEffect(() => engine.setMuted(muted), [engine, muted])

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

    return { engine, tempo, changeTempo, running, toggle, unavailable, saveState, canSave }
}
