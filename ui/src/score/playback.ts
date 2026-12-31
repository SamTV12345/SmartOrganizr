import type { Transposition } from "@/src/player/practice/tuning"
import type { ScoreTransposition } from "./transpose"
import { child, type Score, type ScoreMeasure, type ScoreNote, SEMITONES } from "./scoreNotes"

/** What is to be played, with times in parts of a whole note. */
export interface Sound {
    start: number
    length: number
    midi: number
    /** 0 to 1 */
    volume: number
}

/** Which notes to mark from a moment on. */
export interface Mark {
    start: number
    notes: number[]
    measure: number
}

export interface Performance {
    sounds: Sound[]
    marks: Mark[]
    length: number
    /** Length of one beat, and how many count in. */
    beat: number
    countIn: number
}

/** Positions of measures, from 0, both included. */
export interface MeasureRange {
    from: number
    to: number
}

/** How far an instrument sounds from what is written for it, in semitones. */
const SOUNDING: Record<Transposition, number> = { concert: 0, bb: -2, eb: -9, f: -7 }

const VOLUMES: Record<string, number> = { ppp: 0.25, pp: 0.32, p: 0.42, mp: 0.55, mf: 0.68, f: 0.82, ff: 0.95, fff: 1, sfz: 0.95, sf: 0.95, fz: 0.95 }
const GRACE_LENGTH = 1 / 32

const has = (measure: ScoreMeasure, selector: string) => !!measure.element.querySelector(selector)

const endingOf = (measure: ScoreMeasure) =>
    (measure.element.querySelector('ending[type="start"]')?.getAttribute("number") ?? "").split(/[ ,]+/).map(Number).filter(Boolean)

/** The order in which the measures are played, with repeats and first and second endings. */
export const playOrder = (measures: ScoreMeasure[]): number[] => {
    // Which passes a measure belongs to; empty when it is always played.
    let open: number[] = []
    const endings = measures.map((measure) => {
        const started = endingOf(measure)
        if (started.length > 0) open = started
        const passes = open
        if (has(measure, 'ending[type="stop"], ending[type="discontinue"]')) open = []
        return passes
    })
    const order: number[] = []
    let start = 0
    let pass = 1
    for (let i = 0; i < measures.length; i++) {
        if (has(measures[i], 'repeat[direction="forward"]') && start !== i) {
            start = i
            pass = 1
        }
        const skipped = endings[i].length > 0 && !endings[i].includes(pass)
        if (skipped) continue
        order.push(i)
        if (!has(measures[i], 'repeat[direction="backward"]')) continue
        const passes = Math.max(2, ...endings[i].map((n) => n + 1))
        if (pass < passes) {
            pass++
            i = start - 1
        } else {
            start = i + 1
            pass = 1
        }
    }
    return order
}

const beatOf = ({ beats, beatType }: ScoreMeasure) => {
    if (beatType === 8 && beats % 3 === 0) return { beat: 3 / 8, count: beats / 3 }
    return { beat: 1 / beatType, count: beats }
}

/** Loudness marks of a part: the one before a note counts. */
const volumesOf = (score: Score, part: number): Map<Element, number> => {
    const volumes = new Map<Element, number>()
    let volume = VOLUMES.mf
    for (const measure of score.parts[part]) {
        for (const element of measure.element.children) {
            const mark = element.querySelector("dynamics")?.firstElementChild
            if (element.tagName === "direction" && mark) volume = VOLUMES[mark.tagName] ?? volume
            if (element.tagName === "note") volumes.set(element, volume)
        }
    }
    return volumes
}

const isTiedTo = (note: ScoreNote, type: "start" | "stop") => !!note.element.querySelector(`tie[type="${type}"], tied[type="${type}"]`)

const soundOf = (note: ScoreNote, start: number, volume: number, offset: number): Sound => {
    const accent = note.element.querySelector("accent, strong-accent") ? 0.15 : 0
    const short = note.element.querySelector("staccato, staccatissimo") ? 0.5 : 0.94
    return {
        start,
        length: note.length * (isTiedTo(note, "start") ? 1 : short),
        midi: 12 * (note.octave + 1) + SEMITONES[note.step] + note.alter + offset,
        volume: Math.min(1, volume + accent),
    }
}

/**
 * Works out what to play. It sounds as on the instrument the notes were written for, so it
 * fits when playing along; a chosen octave is added.
 */
export const performanceOf = (score: Score, { from, octave }: ScoreTransposition, range?: MeasureRange): Performance => {
    const offset = SOUNDING[from] + 12 * octave
    const measures = score.parts[0] ?? []
    const order = playOrder(measures).filter((i, k, all) => {
        if (!range) return true
        // A section to practice is played once through, without its repeats.
        return i >= range.from && i <= range.to && all.indexOf(i) === k
    })
    const inMeasure = new Map<number, ScoreNote[]>()
    for (const note of score.notes) inMeasure.set(note.measure, [...(inMeasure.get(note.measure) ?? []), note])
    const volumes = score.parts.map((_, part) => volumesOf(score, part))

    const sounds: Sound[] = []
    const marks: Mark[] = []
    // Notes held over by a tie, which the next one of the same height prolongs.
    let held = new Map<string, Sound>()
    let time = 0
    for (const measure of order) {
        const notes = inMeasure.get(measure) ?? []
        const starting = new Map<number, number[]>()
        const nextHeld = new Map<string, Sound>()
        for (const note of notes) {
            const start = time + note.start
            if (!note.grace) starting.set(start, [...(starting.get(start) ?? []), note.index])
            if (note.rest) continue
            const height = `${note.part}/${note.voice}/${note.step}${note.octave}`
            const before = nextHeld.get(height) ?? held.get(height)
            const sound = soundOf(note, start, volumes[note.part].get(note.element) ?? VOLUMES.mf, offset)
            let playing = sound
            if (note.grace) {
                Object.assign(sound, { start: Math.max(0, start - GRACE_LENGTH), length: GRACE_LENGTH })
                sounds.push(sound)
                continue
            }
            if (before && isTiedTo(note, "stop") && Math.abs(before.start + before.length - start) < 1e-6) {
                before.length += sound.length
                playing = before
            } else {
                sounds.push(sound)
            }
            if (isTiedTo(note, "start")) nextHeld.set(height, playing)
            else nextHeld.delete(height)
        }
        for (const [start, indexes] of [...starting].sort(([a], [b]) => a - b)) marks.push({ start, notes: indexes, measure })
        held = nextHeld
        time += Math.max(...score.parts.map((part) => part[measure]?.length ?? 0))
    }
    sounds.sort((a, b) => a.start - b.start)
    const { beat, count } = beatOf(measures[order[0] ?? 0] ?? { beats: 4, beatType: 4 })
    return { sounds, marks, length: time, beat, countIn: count }
}

/** Number of the first and last measure, for choosing a section. */
export const measureNumbers = (score: Score): string[] => (score.parts[0] ?? []).map((measure) => measure.number)

export const hasNotes = (score: Score) => score.notes.some((note) => child(note.element, "pitch"))
