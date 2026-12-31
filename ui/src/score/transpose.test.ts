import { describe, expect, it } from "vitest"
import { TRANSPOSITIONS, type Transposition } from "@/src/player/practice/tuning"
import { shiftFor, transposeMusicXml, transposePitch, type NotatedPitch } from "./transpose"

const pitch = (name: string): NotatedPitch => {
    const [, step, sign, octave] = name.match(/([A-G])(#{0,2}|b{0,2})(\d)/)!
    return { step, alter: sign.length * (sign.startsWith("b") ? -1 : 1), octave: Number(octave) }
}
const text = ({ step, alter, octave }: NotatedPitch) => step + (alter < 0 ? "b" : "#").repeat(Math.abs(alter)) + octave
const midi = ({ step, alter, octave }: NotatedPitch) => 12 * octave + "C.D.EF.G.A.B".indexOf(step) + alter

const score = (key: number, ...pitches: string[]) =>
    `<score-partwise><part id="P1"><measure number="1"><attributes><key><fifths>${key}</fifths></key></attributes>` +
    pitches.map((name) => {
        const { step, alter, octave } = pitch(name)
        return `<note><pitch><step>${step}</step>${alter ? `<alter>${alter}</alter>` : ""}<octave>${octave}</octave></pitch><accidental>sharp</accidental></note>`
    }).join("") +
    `</measure></part></score-partwise>`

const read = (xml: string) => {
    const doc = new DOMParser().parseFromString(xml, "application/xml")
    const value = (parent: Element, tag: string) => parent.querySelector(tag)?.textContent ?? "0"
    return {
        keys: [...doc.querySelectorAll("fifths")].map((key) => Number(key.textContent)),
        pitches: [...doc.querySelectorAll("pitch")].map((p) => text({ step: value(p, "step"), alter: Number(value(p, "alter")), octave: Number(value(p, "octave")) })),
        signs: doc.querySelectorAll("accidental").length,
    }
}

describe("transposing sheet music", () => {
    it("writes a B flat part for an E flat instrument", () => {
        // B flat trumpet in F major sounds E flat major; an alto saxophone reads C major.
        const { keys, pitches, signs } = read(transposeMusicXml(score(-1, "F4", "Bb4", "C5", "F#5"), { from: "bb", to: "eb", octave: 0 }))
        expect(keys).toEqual([0])
        expect(pitches).toEqual(["C4", "F4", "G4", "C#5"])
        expect(signs).toBe(0)
    })

    it("writes concert pitch for a B flat instrument", () => {
        const { keys, pitches } = read(transposeMusicXml(score(-2, "Bb4", "Eb5", "E5"), { from: "concert", to: "bb", octave: 0 }))
        expect(keys).toEqual([0])
        expect(pitches).toEqual(["C5", "F5", "F#5"])
    })

    it("moves by octaves", () => {
        expect(read(transposeMusicXml(score(0, "C4"), { from: "bb", to: "bb", octave: 1 })).pitches).toEqual(["C5"])
        expect(read(transposeMusicXml(score(0, "C4"), { from: "bb", to: "bb", octave: -1 })).pitches).toEqual(["C3"])
    })

    it("chooses the easier of two equal keys", () => {
        expect(shiftFor(5, 3)).toBe(-9) // B major up by three fifths: A flat instead of G sharp major
        const { keys, pitches } = read(transposeMusicXml(score(5, "B4", "D#5", "F#5"), { from: "concert", to: "eb", octave: 0 }))
        expect(keys).toEqual([-4])
        expect(pitches).toEqual(["Ab4", "C5", "Eb5"])
    })

    it("follows a change of key within the piece", () => {
        const xml = score(0, "C4").replace("</measure>", `</measure><measure number="2"><attributes><key><fifths>6</fifths></key></attributes><note><pitch><step>F</step><alter>1</alter><octave>4</octave></pitch></note></measure>`)
        const { keys, pitches } = read(transposeMusicXml(xml, { from: "concert", to: "bb", octave: 0 }))
        expect(keys).toEqual([2, -4])
        expect(pitches).toEqual(["D4", "Ab4"])
    })

    it("sounds the same for every note, key and pair of instruments", () => {
        const kinds = Object.keys(TRANSPOSITIONS) as Transposition[]
        for (const from of kinds)
            for (const to of kinds)
                for (let key = -7; key <= 7; key++)
                    for (const name of ["C4", "C#4", "Cb4", "E4", "E#4", "F4", "Fb5", "B4", "B#4", "Bb3", "F##4", "Bbb4"]) {
                        const { pitches, keys } = read(transposeMusicXml(score(key, name), { from, to, octave: 0 }))
                        const moved = midi(pitch(pitches[0])) - midi(pitch(name))
                        expect((((moved - TRANSPOSITIONS[to] + TRANSPOSITIONS[from]) % 12) + 12) % 12, `${name} ${from} ${to} ${key}`).toBe(0)
                        expect(Math.abs(moved)).toBeLessThanOrEqual(6)
                        expect(Math.abs(keys[0])).toBeLessThanOrEqual(7)
                        expect(Math.abs(pitch(pitches[0]).alter)).toBeLessThanOrEqual(2)
                    }
    })

    it("there and back gives the original", () => {
        for (const name of ["C4", "F#5", "Bb4", "Eb3"]) {
            const { step, alter, octave } = pitch(name)
            expect(text(transposePitch(transposePitch({ step, alter, octave }, 3), -3))).toBe(name)
        }
    })

    it("leaves music alone when nothing changes", () => {
        const xml = score(0, "C4")
        expect(transposeMusicXml(xml, { from: "bb", to: "bb", octave: 0 })).toBe(xml)
        expect(transposeMusicXml("broken <", { from: "bb", to: "eb", octave: 0 })).toBe("broken <")
    })
})
