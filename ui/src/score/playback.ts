import type { Transposition } from "@/src/player/practice/tuning"
import type { ScoreTransposition } from "./transpose"
import { type Score, type ScoreMeasure, type ScoreNote, SEMITONES } from "./scoreNotes"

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

const beatOf = ({ beats, beatType }: Pick<ScoreMeasure, "beats" | "beatType">) => {
    if (beatType === 8 && beats % 3 === 0) return { beat: 3 / 8, count: beats / 3 }
    return { beat: 1 / beatType, count: beats }
}

/** The first tempo printed in the notes, in the beats that are counted; undefined if there is none. */
export const printedBpm = (musicXml: string): number | undefined => {
    const quarters = Number(/<sound [^>]*tempo="([\d.]+)"/.exec(musicXml)?.[1])
    if (!quarters) return undefined
    const [, beats, beatType] = /<beats>(\d+)<\/beats>\s*<beat-type>(\d+)</.exec(musicXml) ?? ["", "4", "4"]
    return quarters / 4 / beatOf({ beats: Number(beats), beatType: Number(beatType) }).beat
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

/** A section to practice is played once through, without its repeats. */
const orderOf = (measures: ScoreMeasure[], range: MeasureRange | undefined): number[] => {
    if (!range) return playOrder(measures)
    return measures.map((_, i) => i).filter((i) => i >= range.from && i <= range.to)
}

/** Collects the sounds, measure by measure; ties go on from one into the next. */
class SoundCollector {
    readonly sounds: Sound[] = []
    private held = new Map<string, Sound>()

    addMeasure(notes: ScoreNote[], time: number, soundAt: (note: ScoreNote, start: number) => Sound) {
        const held = this.held
        this.held = new Map()
        for (const note of notes) {
            if (note.rest) continue
            const sound = soundAt(note, time + note.start)
            if (note.grace) this.sounds.push({ ...sound, start: Math.max(0, sound.start - GRACE_LENGTH), length: GRACE_LENGTH })
            else this.addNote(note, sound, held)
        }
    }

    /** `before` holds the notes tied over from the measure before. */
    private addNote(note: ScoreNote, sound: Sound, before: Map<string, Sound>) {
        const height = `${note.part}/${note.voice}/${note.step}${note.octave}`
        const tied = isTiedTo(note, "stop") ? (this.held.get(height) ?? before.get(height)) : undefined
        const goesOn = !!tied && Math.abs(tied.start + tied.length - sound.start) < 1e-6
        if (goesOn) tied.length += sound.length
        else this.sounds.push(sound)
        if (isTiedTo(note, "start")) this.held.set(height, goesOn ? tied : sound)
        else this.held.delete(height)
    }
}

const marksOf = (notes: ScoreNote[], time: number, measure: number): Mark[] => {
    const starting = new Map<number, ScoreNote[]>()
    for (const note of notes) {
        if (!note.grace) starting.set(time + note.start, [...(starting.get(time + note.start) ?? []), note])
    }
    return [...starting].sort(([a], [b]) => a - b).map(([start, group]) => ({ start, notes: group.map((note) => note.index), measure }))
}

/**
 * Works out what to play. It sounds as on the instrument the notes were written for, so it
 * fits when playing along; a chosen octave is added.
 */
export const performanceOf = (score: Score, { from, octave }: ScoreTransposition, range?: MeasureRange): Performance => {
    const offset = SOUNDING[from] + 12 * octave
    const measures = score.parts[0] ?? []
    const order = orderOf(measures, range)
    const volumes = score.parts.map((_, part) => volumesOf(score, part))
    const soundAt = (note: ScoreNote, start: number) => soundOf(note, start, volumes[note.part].get(note.element) ?? VOLUMES.mf, offset)

    const collector = new SoundCollector()
    const marks: Mark[] = []
    let time = 0
    for (const measure of order) {
        const notes = score.notes.filter((note) => note.measure === measure)
        collector.addMeasure(notes, time, soundAt)
        marks.push(...marksOf(notes, time, measure))
        time += Math.max(...score.parts.map((part) => part[measure]?.length ?? 0))
    }
    const sounds = collector.sounds.sort((a, b) => a.start - b.start)
    const { beat, count } = beatOf(measures[order[0]] ?? { beats: 4, beatType: 4 })
    return { sounds, marks, length: time, beat, countIn: count }
}

/** Number of the first and last measure, for choosing a section. */
export const measureNumbers = (score: Score): string[] => (score.parts[0] ?? []).map((measure) => measure.number)
