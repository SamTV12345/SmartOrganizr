import type { Transposition } from "@/src/player/practice/tuning"

/** Where the written key of an instrument lies compared to the sounding one, in fifths. */
const FIFTHS: Record<Transposition, number> = { concert: 0, bb: 2, eb: 3, f: 1 }

/** Which instrument the sheet music is for, and which one plays from it. */
export interface ScoreTransposition {
    from: Transposition
    to: Transposition
    octave: number
}

export const NO_TRANSPOSITION: ScoreTransposition = { from: "concert", to: "concert", octave: 0 }

const STEPS = "FCGDAEB"
const SEMITONES: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }

const mod = (a: number, b: number) => ((a % b) + b) % b

/** Moves a key by fifths; keys with more than six signs are written with the other sign. */
export const shiftFor = (key: number, fifths: number): number => {
    const target = key + fifths
    if (target > 6) return fifths - 12
    if (target < -6) return fifths + 12
    return fifths
}

export interface NotatedPitch {
    step: string
    alter: number
    octave: number
}

/**
 * Moves a pitch by fifths (which decides how it is written) to the nearest octave.
 * On the line of fifths ... F C G D A E B F# C# ... every note has its place, so a sharp
 * stays a sharp of the new key and never turns into a flat.
 */
export const transposePitch = ({ step, alter, octave }: NotatedPitch, fifths: number, octaves = 0): NotatedPitch => {
    let semitones = mod(fifths * 7, 12)
    if (semitones > 6) semitones -= 12
    const midi = 12 * octave + SEMITONES[step] + alter + semitones + 12 * octaves
    let place = STEPS.indexOf(step) + 7 * alter + fifths
    // No triple signs, and no double ones the original does not have.
    const limit = Math.abs(alter) > 1 ? 2 : 1
    if (Math.floor(place / 7) > limit) place -= 12
    if (Math.floor(place / 7) < -limit) place += 12
    const nextStep = STEPS[mod(place, 7)]
    const nextAlter = Math.floor(place / 7)
    return { step: nextStep, alter: nextAlter, octave: Math.round((midi - SEMITONES[nextStep] - nextAlter) / 12) }
}

const numberIn = (parent: Element, tag: string) => Number(parent.querySelector(tag)?.textContent ?? 0)

const writePitch = (pitch: Element, { step, alter, octave }: NotatedPitch) => {
    const add = (tag: string, value: string | number) => {
        const element = pitch.ownerDocument.createElement(tag)
        element.textContent = String(value)
        return element
    }
    pitch.replaceChildren(add("step", step), ...(alter ? [add("alter", alter)] : []), add("octave", octave))
}

/** How far the written notes move, in steps of the staff and in semitones. */
export const writtenShift = ({ from, to, octave }: ScoreTransposition): { steps: number; semitones: number } => {
    const c = transposePitch({ step: "C", alter: 0, octave: 0 }, shiftFor(0, FIFTHS[to] - FIFTHS[from]), octave)
    return { steps: "CDEFGAB".indexOf(c.step) + 7 * c.octave, semitones: SEMITONES[c.step] + c.alter + 12 * c.octave }
}

/** Rewrites MusicXML for another instrument, so that it sounds the same as before. */
export const transposeMusicXml = (musicXml: string, { from, to, octave }: ScoreTransposition): string => {
    const wanted = FIFTHS[to] - FIFTHS[from]
    if (wanted === 0 && octave === 0) return musicXml
    const score = new DOMParser().parseFromString(musicXml, "application/xml")
    if (score.querySelector("parsererror")) return musicXml
    for (const part of score.querySelectorAll("part")) {
        let fifths = shiftFor(0, wanted)
        for (const element of part.querySelectorAll("key, pitch")) {
            if (element.tagName === "key") {
                const key = numberIn(element, "fifths")
                fifths = shiftFor(key, wanted)
                element.querySelector("fifths")!.textContent = String(key + fifths)
                continue
            }
            const step = element.querySelector("step")?.textContent ?? "C"
            writePitch(element, transposePitch({ step, alter: numberIn(element, "alter"), octave: numberIn(element, "octave") }, fifths, octave))
        }
    }
    // The signs in front of the notes follow from the new key; the drawing works them out.
    score.querySelectorAll("accidental").forEach((sign) => sign.remove())
    return new XMLSerializer().serializeToString(score)
}
