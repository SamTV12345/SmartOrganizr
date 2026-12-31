import { useCallback, useEffect, useMemo, useState, useSyncExternalStore } from "react"
import { measureNumbers, type Performance, performanceOf } from "./playback"
import { parseMusicXml, readScore } from "./scoreNotes"
import { ScorePlayer } from "./scorePlayer"
import type { ScoreTransposition } from "./transpose"

const NONE: number[] = []

const tryRead = (musicXml: string | undefined) => {
    try {
        return musicXml ? readScore(parseMusicXml(musicXml)) : undefined
    } catch {
        return undefined
    }
}

/** Plays read notes, given as they were written, and says which ones sound right now. */
export const useScorePlayback = (noteId: string | undefined, musicXml: string | undefined, transposition: ScoreTransposition, bpm: number) => {
    const [player] = useState(() => new ScorePlayer())
    const state = useSyncExternalStore(player.subscribe, player.getState)
    const [performance, setPerformance] = useState<Performance>()
    const [countIn, setCountIn] = useState(true)
    const [loop, setLoop] = useState(false)
    /** The chosen section belongs to one piece. */
    const [chosen, setChosen] = useState<{ noteId?: string; from: number; to: number }>()
    const range = chosen?.noteId === noteId ? chosen : undefined
    const [unavailable, setUnavailable] = useState(false)

    const score = useMemo(() => tryRead(musicXml), [musicXml])
    const numbers = useMemo(() => (score ? measureNumbers(score) : []), [score])
    const last = numbers.length
    const from = Math.min(range?.from ?? 1, last)
    const to = Math.min(range?.to ?? last, last)
    const whole = from === 1 && to === last

    useEffect(() => () => player.dispose(), [player])
    useEffect(() => player.setTempo(bpm), [player, bpm])
    useEffect(() => player.setLoop(loop), [player, loop])
    // Other notes, or the same ones for another instrument: what is playing no longer fits.
    useEffect(() => () => player.stop(), [player, musicXml, transposition])
    useEffect(() => player.stop(), [player, from, to])

    const running = state.status !== "stopped"
    const toggle = useCallback(() => {
        if (player.getState().status !== "stopped") return player.stop()
        if (!score) return
        const next = performanceOf(score, transposition, whole ? undefined : { from: from - 1, to: to - 1 })
        try {
            player.start(next, { bpm, countIn, loop })
            setPerformance(next)
            setUnavailable(false)
        } catch {
            setUnavailable(true)
        }
    }, [player, score, transposition, whole, from, to, bpm, countIn, loop])

    /** Measures count from 1; a section always holds at least one. */
    const chooseFrom = (value: number) => {
        const next = Math.min(Math.max(1, value), last)
        setChosen({ noteId, from: next, to: Math.max(next, to) })
    }
    const chooseTo = (value: number) => {
        const next = Math.min(Math.max(1, value), last)
        setChosen({ noteId, from: Math.min(from, next), to: next })
    }

    const mark = state.status === "playing" ? performance?.marks[state.mark] : undefined
    const beat = useMemo(() => (score ? performanceOf(score, transposition, { from: from - 1, to: from - 1 }).beat : 1 / 4), [score, transposition, from])
    return {
        running,
        toggle,
        stop: useCallback(() => player.stop(), [player]),
        notes: mark?.notes ?? NONE,
        beat,
        countIn,
        setCountIn,
        loop,
        setLoop,
        from,
        to,
        chooseFrom,
        chooseTo,
        unavailable,
    }
}

export type ScorePlayback = ReturnType<typeof useScorePlayback>
