import { describe, expect, it } from "vitest"
import { applyEdit, describeNote, type Edit, isCorrected, stepFrom } from "./edit"
import { child, numberOf, parseMusicXml, readScore, textOf } from "./scoreNotes"

const TYPES: Record<number, string> = { 1: "whole", 2: "half", 4: "quarter", 8: "eighth", 16: "16th" }
/** "F#4/4" is F sharp 4 as a quarter note with a printed sharp; "r/4" a rest; "+A4/4" sounds with the note before. */
const note = (text: string) => {
    const [, chord, name, sign, octave, kind] = /^(\+?)([A-Gr])([#bn]?)(\d?)\/(\d+)$/.exec(text)!
    const alter = { "#": 1, b: -1 }[sign]
    const accidental = { "#": "sharp", b: "flat", n: "natural" }[sign]
    return `<note>${chord ? "<chord/>" : ""}${name === "r" ? "<rest/>" : `<pitch><step>${name}</step>${alter ? `<alter>${alter}</alter>` : ""}<octave>${octave}</octave></pitch>`}<duration>${8 / Number(kind)}</duration><voice>1</voice><type>${TYPES[Number(kind)]}</type>${accidental ? `<accidental>${accidental}</accidental>` : ""}</note>`
}
const score = (measures: string[], key = 0) =>
    `<score-partwise version="4.0"><part-list><score-part id="P1"><part-name>1</part-name></score-part></part-list><part id="P1">${measures
        .map((m, i) => `<measure number="${i + 1}">${i ? "" : `<attributes><divisions>2</divisions><key><fifths>${key}</fifths></key><time><beats>4</beats><beat-type>4</beat-type></time><clef><sign>G</sign><line>2</line></clef></attributes>`}${m.startsWith("<") ? m : m.split(" ").map(note).join("")}</measure>`)
        .join("")}</part></score-partwise>`

/** Sounding notes with their length in quarters. */
const sounding = (xml: string) =>
    readScore(parseMusicXml(xml)).notes.map((n) => `${n.rest ? "r" : n.step + ({ 1: "#", [-1]: "b" }[n.alter] ?? "") + n.octave}/${Number((n.length * 4).toFixed(3))}`).join(" ")
const edit = (xml: string, index: number, ...edits: Edit[]) => edits.reduce((x, e) => applyEdit(x, index, e).musicXml, xml)
const beams = (xml: string) => readScore(parseMusicXml(xml)).notes.map((n) => textOf(n.element, "beam").slice(0, 1) || "-").join("")

describe("correcting read notes", () => {
    it("moves a note on the staff and across octaves", () => {
        const xml = score(["B4/4 C5/4 r/2"])
        expect(sounding(edit(xml, 0, { type: "move", steps: 1 }))).toBe("C5/1 C5/1 r/2")
        expect(sounding(edit(xml, 1, { type: "move", steps: -1 }))).toBe("B4/1 B4/1 r/2")
        expect(sounding(edit(xml, 1, { type: "move", steps: 7 }))).toBe("B4/1 C6/1 r/2")
        expect(sounding(edit(xml, 2, { type: "move", steps: 1 }))).toBe(sounding(xml))
    })

    it("takes the key into account when a note moves", () => {
        expect(sounding(edit(score(["A4/1"], -1), 0, { type: "move", steps: 1 }))).toBe("Bb4/4")
    })

    it("lets a sign count until the end of the measure", () => {
        const xml = score(["F4/4 G4/4 F4/4 F5/4", "F4/1"])
        const sharp = edit(xml, 0, { type: "sign", sign: "sharp" })
        expect(sounding(sharp)).toBe("F#4/1 G4/1 F#4/1 F5/1 F4/4")
        expect(sounding(edit(sharp, 2, { type: "sign", sign: "natural" }))).toBe("F#4/1 G4/1 F4/1 F5/1 F4/4")
        expect(sounding(edit(sharp, 0, { type: "sign", sign: null }))).toBe(sounding(xml))
    })

    it("carries a sign over a tie into the next measure, but not further", () => {
        const tied = edit(score(["G4/2 F4/2", "F4/2 F4/2"]), 1, { type: "tie" })
        expect(sounding(edit(tied, 1, { type: "sign", sign: "sharp" }))).toBe("G4/2 F#4/2 F#4/2 F4/2")
    })

    it("changes the key for all notes without a sign", () => {
        const xml = score(["B4/4 Bn4/4 E4/2", "E4/2 B4/2"])
        expect(sounding(edit(xml, 0, { type: "key", fifths: -2 }))).toBe("Bb4/1 B4/1 Eb4/2 Eb4/2 Bb4/2")
    })

    it("changes lengths, also to finer ones than were there before", () => {
        const xml = score(["A4/4 B4/4 C5/2"])
        const dotted = edit(xml, 0, { type: "length", kind: 4, dotted: true })
        expect(sounding(dotted)).toBe("A4/1.5 B4/1 C5/2")
        const fine = edit(dotted, 1, { type: "length", kind: 32, dotted: true })
        expect(sounding(fine)).toBe("A4/1.5 B4/0.188 C5/2")
        for (const duration of parseMusicXml(fine).querySelectorAll("duration")) expect(Number.isInteger(Number(duration.textContent))).toBe(true)
    })

    it("tells how much a measure is too long or too short", () => {
        const info = (xml: string) => describeNote(readScore(parseMusicXml(xml)), 0)!.surplus
        const xml = score(["A4/4 B4/4 C5/2"])
        expect(info(xml)).toBe(0)
        expect(info(edit(xml, 0, { type: "length", kind: 2, dotted: false }))).toBe(1 / 4)
        expect(info(edit(xml, 0, { type: "length", kind: 8, dotted: false }))).toBe(-1 / 8)
    })

    it("joins short notes with beams, beat by beat", () => {
        const xml = score(["A4/4 A4/4 A4/4 A4/8 A4/8"])
        expect(beams(edit(xml, 0, { type: "length", kind: 8, dotted: false }, { type: "insert" }))).toBe("be--be")
        const fine = readScore(parseMusicXml(edit(score(["A4/8 A4/8 r/4 r/2"]), 1, { type: "length", kind: 16, dotted: false })))
        expect(Array.from(fine.notes[1].element.querySelectorAll("beam")).map((b) => b.textContent)).toEqual(["end", "backward hook"])
    })

    it("inserts and deletes notes and selects the right one", () => {
        const xml = score(["A4/4 B4/4 C5/2"])
        const inserted = applyEdit(xml, 1, { type: "insert" })
        expect(sounding(inserted.musicXml)).toBe("A4/1 B4/1 B4/1 C5/2")
        expect(inserted.selected).toBe(2)
        expect(sounding(edit(inserted.musicXml, 2, { type: "delete" }))).toBe(sounding(xml))
        expect(sounding(edit(score(["A4/1"]), 0, { type: "delete" }))).toBe("r/4")
    })

    it("turns notes into rests and back, also a rest for the whole measure", () => {
        const xml = score(["A4/4 B4/4 r/2"])
        expect(sounding(edit(xml, 1, { type: "rest" }))).toBe("A4/1 r/1 r/2")
        expect(sounding(edit(xml, 2, { type: "rest" }))).toBe("A4/1 B4/1 B4/2")
        const whole = score(['<note><rest measure="yes"/><duration>8</duration><voice>1</voice></note>'])
        expect(sounding(edit(whole, 0, { type: "rest" }))).toBe("B4/4")
    })

    it("keeps the rest of a chord", () => {
        const xml = score(["C4/2 +E4/2 +G4/2 C4/2"])
        expect(sounding(edit(xml, 0, { type: "delete" }))).toBe("E4/2 G4/2 C4/2")
        expect(sounding(edit(xml, 1, { type: "delete" }))).toBe("C4/2 G4/2 C4/2")
        expect(sounding(edit(xml, 2, { type: "length", kind: 4, dotted: false }))).toBe("C4/1 E4/1 G4/1 C4/2")
        expect(sounding(edit(xml, 1, { type: "rest" }))).toBe("r/2 C4/2")
    })

    it("ties equal notes only and drops the tie when one of them moves", () => {
        const xml = score(["A4/2 A4/2", "B4/1"])
        const ties = (x: string) => parseMusicXml(x).querySelectorAll("tie, tied").length
        const tied = edit(xml, 0, { type: "tie" })
        expect(ties(tied)).toBe(4)
        expect(ties(edit(xml, 1, { type: "tie" }))).toBe(0)
        expect(ties(edit(tied, 0, { type: "tie" }))).toBe(0)
        expect(ties(edit(tied, 1, { type: "move", steps: 1 }))).toBe(0)
        expect(ties(edit(tied, 0, { type: "delete" }))).toBe(0)
        expect(parseMusicXml(edit(tied, 0, { type: "insert" })).querySelectorAll("tie, tied").length).toBe(0)
    })

    it("hands slurs and tuplets over to the neighbor", () => {
        const slur = (type: string) => `<notations><slur type="${type}" number="1"/></notations></note>`
        const notes = ["A4/4", "B4/4", "C5/2"].map(note)
        const xml = score([notes[0].replace("</note>", slur("start")) + notes[1] + notes[2].replace("</note>", slur("stop"))])
        const slurs = (x: string) => readScore(parseMusicXml(x)).notes.map((n) => n.element.querySelector("slur")?.getAttribute("type") ?? "-").join()
        expect(slurs(edit(xml, 0, { type: "delete" }))).toBe("start,stop")
        expect(slurs(edit(xml, 0, { type: "delete" }, { type: "delete" }))).toBe("-")
        expect(slurs(edit(xml, 2, { type: "rest" }))).toBe("start,stop,-")

        const triplet = `<time-modification><actual-notes>3</actual-notes><normal-notes>2</normal-notes></time-modification>`
        const eighths = [`<notations><tuplet type="start"/></notations>`, "", `<notations><tuplet type="stop"/></notations>`].map((marks) =>
            note("A4/8").replace("<duration>1<", "<duration>2<").replace("</note>", triplet + marks + "</note>"))
        const triplets = score([eighths.join("")]).replace("<divisions>2<", "<divisions>6<")
        expect(sounding(triplets)).toBe("A4/0.333 A4/0.333 A4/0.333")
        const tuplets = (x: string) => Array.from(parseMusicXml(x).querySelectorAll("tuplet")).map((e) => e.getAttribute("type")).join()
        expect(tuplets(edit(triplets, 0, { type: "delete" }))).toBe("start,stop")
        expect(tuplets(edit(triplets, 0, { type: "rest" }))).toBe("start,stop")
        expect(sounding(edit(triplets, 1, { type: "length", kind: 4, dotted: false }))).toBe("A4/0.333 A4/0.667 A4/0.333")
    })

    it("keeps a second voice at its place", () => {
        const second = `<backup><duration>8</duration></backup>${note("C4/1").replace("<voice>1", "<voice>2")}`
        const xml = score([["A4/4", "B4/4", "C5/2"].map(note).join("") + second])
        for (const change of [{ type: "length", kind: 2, dotted: false }, { type: "insert" }, { type: "delete" }] as Edit[]) {
            const notes = readScore(parseMusicXml(edit(xml, 0, change))).notes
            expect(notes[notes.length - 1].start, change.type).toBe(0)
        }
    })

    it("steps over rests that go over several measures", () => {
        const rest = '<note><rest measure="yes"/><duration>8</duration><voice>1</voice></note>'
        const xml = score(["A4/1", `<attributes><measure-style><multiple-rest>2</multiple-rest></measure-style></attributes>${rest}`, rest, "B4/1"])
        const read = readScore(parseMusicXml(xml))
        expect([stepFrom(read, undefined, 1), stepFrom(read, 0, 1), stepFrom(read, 3, -1), stepFrom(read, 3, 1)]).toEqual([0, 3, 0, undefined])
    })

    it("marks corrected notes once and keeps the order MusicXML asks for", () => {
        const xml = score(["A4/4 A4/4 r/2"])
        expect(isCorrected(xml)).toBe(false)
        const out = edit(xml, 0, { type: "tie" }, { type: "length", kind: 8, dotted: true }, { type: "sign", sign: "flat" })
        expect(isCorrected(out)).toBe(true)
        expect(out.match(/"corrected"/g)).toHaveLength(1)
        const first = readScore(parseMusicXml(out)).notes[0].element
        expect(Array.from(first.children).map((c) => c.tagName)).toEqual(["pitch", "duration", "tie", "voice", "type", "dot", "accidental", "notations"])
        expect(numberOf(child(first, "pitch"), "alter")).toBe(-1)
    })
})
