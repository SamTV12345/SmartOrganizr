/** Reads MusicXML into a flat list of notes with their place in time. Lengths are parts of a whole note. */

export interface ScoreNote {
    /** Position among all <note> elements; the same for the drawing, playing and editing. */
    index: number
    element: Element
    part: number
    /** Position of the measure in its part, from 0. */
    measure: number
    start: number
    length: number
    voice: string
    grace: boolean
    chord: boolean
    rest: boolean
    step: string
    alter: number
    octave: number
}

export interface ScoreMeasure {
    element: Element
    /** The number printed on the sheet. */
    number: string
    /** How long the music in it is. */
    length: number
    /** How long it should be. */
    nominal: number
    beats: number
    beatType: number
    /** Flats (negative) or sharps of the key. */
    key: number
    /** A pickup may be shorter. */
    implicit: boolean
}

export interface Score {
    document: Document
    notes: ScoreNote[]
    /** Measures of each part. */
    parts: ScoreMeasure[][]
}

export const SEMITONES: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }

export const child = (parent: Element | null | undefined, tag: string) => Array.from(parent?.children ?? []).find((c) => c.tagName === tag)
export const textOf = (parent: Element | null | undefined, tag: string) => child(parent, tag)?.textContent?.trim() ?? ""
export const numberOf = (parent: Element | null | undefined, tag: string, otherwise = 0) => {
    const text = textOf(parent, tag)
    return text === "" || Number.isNaN(Number(text)) ? otherwise : Number(text)
}

export const parseMusicXml = (musicXml: string): Document => {
    const document = new DOMParser().parseFromString(musicXml, "application/xml")
    if (document.querySelector("parsererror") || !document.querySelector("score-partwise")) throw new Error("not MusicXML")
    return document
}

const readNote = (element: Element, divisions: number) => {
    const pitch = child(element, "pitch")
    return {
        element,
        length: numberOf(element, "duration") / (4 * divisions),
        voice: textOf(element, "voice") || "1",
        grace: !!child(element, "grace"),
        chord: !!child(element, "chord"),
        rest: !pitch,
        step: textOf(pitch, "step"),
        alter: numberOf(pitch, "alter"),
        octave: numberOf(pitch, "octave"),
    }
}

export const readScore = (document: Document): Score => {
    const notes: ScoreNote[] = []
    const parts = Array.from(document.querySelectorAll("part")).map((part, partIndex) => {
        let divisions = 1
        const signature = { beats: 4, beatType: 4, key: 0 }
        return Array.from(part.children).filter((c) => c.tagName === "measure").map((measure, measureIndex): ScoreMeasure => {
            let time = 0
            let end = 0
            let last = 0 // start of the last note, for chords
            for (const element of measure.children) {
                if (element.tagName === "attributes") {
                    divisions = numberOf(element, "divisions", divisions)
                    const time = child(element, "time")
                    signature.beats = numberOf(time, "beats", signature.beats)
                    signature.beatType = numberOf(time, "beat-type", signature.beatType)
                    signature.key = numberOf(child(element, "key"), "fifths", signature.key)
                }
                const length = numberOf(element, "duration") / (4 * divisions)
                if (element.tagName === "backup") time -= length
                if (element.tagName === "forward") time += length
                if (element.tagName === "note") {
                    const note = readNote(element, divisions)
                    const start = note.chord ? last : time
                    notes.push({ ...note, index: notes.length, part: partIndex, measure: measureIndex, start })
                    last = start
                    if (!note.chord) time += length
                }
                end = Math.max(end, time)
            }
            return {
                element: measure,
                number: measure.getAttribute("number") ?? String(measureIndex + 1),
                length: end,
                nominal: signature.beats / signature.beatType,
                ...signature,
                implicit: measure.getAttribute("implicit") === "yes",
            }
        })
    })
    return { document, notes, parts }
}
