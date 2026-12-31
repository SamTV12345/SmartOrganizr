import { describe, expect, it } from "vitest"
import { performanceOf, playOrder, printedBpm } from "./playback"
import { markAt, PlayClock } from "./scorePlayer"
import { parseMusicXml, readScore } from "./scoreNotes"
import { NO_TRANSPOSITION } from "./transpose"

const n = (step: string, quarters: number, extra = "") => `<note><pitch><step>${step}</step><octave>4</octave></pitch><duration>${quarters}</duration><voice>1</voice>${extra}</note>`
const read = (measures: string[], beats = 4, type = 4) =>
    readScore(parseMusicXml(`<score-partwise><part id="P1">${measures.map((m, i) => `<measure number="${i + 1}">${i ? "" : `<attributes><divisions>1</divisions><time><beats>${beats}</beats><beat-type>${type}</beat-type></time></attributes>`}${m}</measure>`).join("")}</part></score-partwise>`))
const forward = '<barline location="left"><repeat direction="forward"/></barline>'
const back = '<barline location="right"><repeat direction="backward"/></barline>'
const ending = (number: number, inner: string) => `<barline location="left"><ending number="${number}" type="start"/></barline>${inner}<barline location="right"><ending number="${number}" type="stop"/>${number === 1 ? '<repeat direction="backward"/>' : ""}</barline>`
const bar = n("C", 4)
const order = (...measures: string[]) => playOrder(read(measures).parts[0]).join("")

describe("playing read notes", () => {
    it("follows repeats and endings", () => {
        expect(order(bar, bar)).toBe("01")
        expect(order(bar, bar + back, bar)).toBe("01012")
        expect(order(bar, forward + bar, bar + back, bar)).toBe("012123")
        expect(order(bar, ending(1, bar), ending(2, bar), bar)).toBe("01023")
        expect(order(bar + back, bar + back, bar)).toBe("00112")
        expect(order(forward + bar, ending(1, bar), ending(2, bar), forward + bar + back)).toBe("010233")
    })

    it("joins tied notes, shortens staccato and knows the loudness", () => {
        const tie = (type: string) => `<tie type="${type}"/>`
        const { sounds, length } = performanceOf(
            read([n("C", 2, "<notations><articulations><staccato/></articulations></notations>") + n("D", 2, tie("start")), n("D", 2, tie("stop")) + "<direction><direction-type><dynamics><ff/></dynamics></direction-type></direction>" + n("E", 2)]),
            NO_TRANSPOSITION,
        )
        expect(length).toBe(2)
        expect(sounds.map((s) => s.midi)).toEqual([60, 62, 64])
        expect(sounds[0].length).toBe(0.25)
        expect(sounds[1].length).toBeCloseTo(0.5 + 0.47)
        expect(sounds[2].volume).toBeGreaterThan(sounds[0].volume)
    })

    it("sounds as on the instrument the notes are for", () => {
        const midi = (t: Partial<typeof NO_TRANSPOSITION>) => performanceOf(read([bar]), { ...NO_TRANSPOSITION, ...t }).sounds[0].midi
        expect(midi({ from: "bb", to: "eb" })).toBe(58)
        expect(midi({ from: "f", octave: 1 })).toBe(65)
    })

    it("plays a section once and marks its notes", () => {
        const { sounds, marks, length } = performanceOf(read([bar, n("D", 2) + n("E", 2), n("F", 4) + back, bar]), NO_TRANSPOSITION, { from: 1, to: 2 })
        expect(sounds.map((s) => s.midi)).toEqual([62, 64, 65])
        expect(marks).toEqual([{ start: 0, notes: [1], measure: 1 }, { start: 0.5, notes: [2], measure: 1 }, { start: 1, notes: [3], measure: 2 }])
        expect(length).toBe(2)
    })

    it("counts in with the beats of the meter", () => {
        expect(performanceOf(read([bar], 6, 8), NO_TRANSPOSITION)).toMatchObject({ beat: 3 / 8, countIn: 2 })
        expect(performanceOf(read([bar], 2, 2), NO_TRANSPOSITION)).toMatchObject({ beat: 1 / 2, countIn: 2 })
        expect(performanceOf(read([bar], 3, 4), NO_TRANSPOSITION)).toMatchObject({ beat: 1 / 4, countIn: 3 })
    })

    it("keeps its place when the tempo changes", () => {
        const clock = new PlayClock(10, -1, 1 / 4, 60) // a quarter note per second
        expect(clock.timeAt(0)).toBe(14)
        clock.changeTempo(14, 1 / 4, 120)
        expect(clock.positionAt(14)).toBe(0)
        expect(clock.timeAt(1)).toBe(16)
        expect(clock.positionAt(15)).toBe(0.5)
    })

    it("finds the notes for a moment", () => {
        const performance = performanceOf(read([n("C", 1) + n("D", 1) + n("E", 2)]), NO_TRANSPOSITION)
        expect([0, 0.1, 0.25, 0.4, 0.5, 0.99].map((p) => markAt(performance, p))).toEqual([0, 0, 1, 1, 2, 2])
    })
})

describe("printed tempo", () => {
    const score = (beats: number, beatType: number, tempo: string) =>
        `<time><beats>${beats}</beats><beat-type>${beatType}</beat-type></time><direction><sound tempo="${tempo}"/></direction><sound tempo="200"/>`
    it("is counted in the beats of the time signature", () => {
        expect(printedBpm(score(4, 4, "68"))).toBe(68)
        expect(printedBpm(score(2, 2, "192"))).toBe(96)
        expect(printedBpm(score(6, 8, "87"))).toBe(58)
        expect(printedBpm("<score/>")).toBeUndefined()
    })
})
