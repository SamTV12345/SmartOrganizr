import type { Transposition } from "@/src/player/practice/tuning"
import { type ScoreTransposition, transposeMusicXml, writtenShift } from "./transpose"

/** From the printed note to the sounding one: steps and semitones. Same intervals as in playback.ts. */
const SOUNDS: Record<Transposition, [diatonic: number, chromatic: number]> = {
    concert: [0, 0],
    bb: [-1, -2],
    eb: [-5, -9],
    f: [-4, -7],
}

/** What stands before <transpose> in <attributes>. */
const BEFORE_TRANSPOSE = ["footnote", "level", "divisions", "key", "time", "staves", "part-symbol", "instrument", "clef", "staff-details"]

const isTransposed = ({ from, to, octave }: ScoreTransposition) => from !== to || octave !== 0

const element = (score: Document, name: string, ...children: (Element | string)[]) => {
    const created = score.createElement(name)
    created.append(...children)
    return created
}

/** Tells the notation program how the written notes sound: as they did before they were transposed. */
const addSound = (score: Document, part: Element, transposition: ScoreTransposition) => {
    const [diatonic, chromatic] = SOUNDS[transposition.from]
    const { steps, semitones } = writtenShift(transposition)
    if (chromatic === semitones) return
    const transpose = element(score, "transpose", element(score, "diatonic", String(diatonic - steps)), element(score, "chromatic", String(chromatic - semitones)))

    let attributes = part.querySelector("measure > attributes")
    if (!attributes) {
        attributes = element(score, "attributes")
        part.querySelector("measure")?.prepend(attributes)
    }
    attributes.querySelector(":scope > transpose")?.remove()
    const before = [...attributes.children].filter((child) => BEFORE_TRANSPOSE.includes(child.tagName)).pop()
    if (before) before.after(transpose)
    else attributes.prepend(transpose)
}

/** The notes as shown, for MuseScore and other notation programs. */
export const exportMusicXml = (musicXml: string, transposition: ScoreTransposition, title: string): string => {
    const score = new DOMParser().parseFromString(transposeMusicXml(musicXml, transposition), "application/xml")
    if (score.querySelector("parsererror")) return musicXml
    score.querySelector("score-partwise > work")?.remove()
    score.documentElement.prepend(element(score, "work", element(score, "work-title", title)))
    score.querySelectorAll("score-partwise > part").forEach((part) => addSound(score, part, transposition))
    const xml = new XMLSerializer().serializeToString(score)
    return xml.startsWith("<?xml") ? xml : `<?xml version="1.0" encoding="UTF-8"?>\n${xml}`
}

/** "Alte Kameraden (Es).musicxml"; without what file systems do not like. */
export const exportFileName = (title: string, transposition: ScoreTransposition, instrument: string) => {
    const name = title.replace(/[\\/:*?"<>|\p{Cc}]+/gu, " ").replace(/\s+/g, " ").trim().replace(/^\.+/, "") || "notes"
    return `${name}${isTransposed(transposition) ? ` (${instrument})` : ""}.musicxml`
}
