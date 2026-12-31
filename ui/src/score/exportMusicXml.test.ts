import { describe, expect, it } from "vitest"
import { exportFileName, exportMusicXml } from "./exportMusicXml"
import type { ScoreTransposition } from "./transpose"

const xml = `<?xml version="1.0"?><score-partwise version="4.0"><identification/><part-list><score-part id="P1"><part-name>1</part-name></score-part></part-list><part id="P1"><measure number="1"><attributes><divisions>1</divisions><key><fifths>0</fifths></key><clef><sign>G</sign><line>2</line></clef><measure-style><multiple-rest>2</multiple-rest></measure-style></attributes><note><pitch><step>C</step><octave>5</octave></pitch><duration>4</duration><type>whole</type></note></measure></part></score-partwise>`
const parse = (text: string) => new DOMParser().parseFromString(text, "application/xml")
const as = (from: ScoreTransposition["from"], to: ScoreTransposition["to"], octave = 0): ScoreTransposition => ({ from, to, octave })

const SEMITONES: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }
/** What a notation program plays for the only note. */
const sound = (transposition: ScoreTransposition) => {
    const score = parse(exportMusicXml(xml, transposition, "x"))
    const number = (name: string) => Number(score.querySelector(name)?.textContent ?? 0)
    return SEMITONES[score.querySelector("step")!.textContent!] + number("alter") + 12 * number("octave") + number("chromatic")
}

describe("MusicXML export", () => {
    it("adds the title as the first element, whatever is in it", () => {
        const score = parse(exportMusicXml(xml, as("concert", "concert"), "Dorf & <Stadt>"))
        expect(score.documentElement.firstElementChild?.tagName).toBe("work")
        expect(score.querySelector("work-title")?.textContent).toBe("Dorf & <Stadt>")
        expect(score.querySelector("transpose")).toBeNull()
    })

    it("sounds the same for every instrument", () => {
        const original = 5 * 12
        expect(sound(as("concert", "concert"))).toBe(original)
        for (const to of ["concert", "bb", "eb", "f"] as const) {
            for (const octave of [-1, 0, 2]) {
                expect(sound(as("concert", to, octave)), `concert to ${to} ${octave}`).toBe(original)
                expect(sound(as("bb", to, octave)), `bb to ${to} ${octave}`).toBe(original - 2)
            }
        }
    })

    it("puts the transposition where MusicXML wants it", () => {
        const score = parse(exportMusicXml(xml, as("bb", "bb"), "x"))
        const names = [...score.querySelector("attributes")!.children].map((child) => child.tagName)
        expect(names).toEqual(["divisions", "key", "clef", "transpose", "measure-style"])
        expect(score.querySelector("diatonic")?.textContent).toBe("-1")
    })

    it("does it once when exported again", () => {
        const twice = parse(exportMusicXml(exportMusicXml(xml, as("bb", "bb"), "a"), as("bb", "bb"), "b"))
        expect(twice.querySelectorAll("work, transpose")).toHaveLength(2)
        expect(twice.querySelector("work-title")?.textContent).toBe("b")
    })

    it("names the file so that every system can save it", () => {
        expect(exportFileName("Alte Kameraden", as("bb", "bb"), "B")).toBe("Alte Kameraden.musicxml")
        expect(exportFileName("Alte Kameraden", as("bb", "eb"), "Es")).toBe("Alte Kameraden (Es).musicxml")
        expect(exportFileName('Nr. 1/2: "Was?"', as("bb", "bb"), "B")).toBe("Nr. 1 2 Was.musicxml")
        expect(exportFileName("..", as("bb", "bb"), "B")).toBe("notes.musicxml")
    })
})
