import { describe, expect, it } from "vitest"
import { isSamePart, parsePartName } from "./partName"
import { namesOf, type PageText, partsOf, segmentsOf, suggestParts, toggleSkipped, toggleStart, type Word } from "./suggestParts"

/** A line of words at a place of the page. */
const line = (text: string, x = 0.08, y = 0.05, height = 0.012): Word[] => {
    let at = x
    return text.split(" ").map((word) => {
        const width = word.length * height * 0.75
        const placed = { text: word, x: at, y, width, height }
        at += width + height * 0.4
        return placed
    })
}
const page = (...lines: Word[][]): PageText => ({ words: lines.flat(), blank: false })
const BLANK: PageText = { words: [], blank: true }
const parts = (pages: PageText[]) => partsOf(suggestParts(pages, (part) => part.german)).map((p) => `${p.name}: ${p.pages.map((n) => n + 1).join(",")}`)

describe("names of parts", () => {
    it.each([
        ["2nd Clarinet in Bb", "clarinet", "2", "", "b"],
        ["2. Klarinette in B", "clarinet", "2", "", "b"],
        ["Bassklarinette", "clarinet", "", "bass", ""],
        ["Es-Klarinette", "clarinet", "", "", "es"],
        ["Alto Saxophone 1", "saxophone", "1", "alto", ""],
        ["Es-Altsaxophon I", "saxophone", "1", "alto", "es"],
        ["1. Flügelhorn", "flugelhorn", "1", "", ""],
        ["1. Fliigelhorn", "flugelhorn", "1", "", ""],
        ["Tenorhorn in B", "tenorhorn", "", "", "b"],
        ["3. Hom in F", "horn", "3", "", "f"],
        ["1st & 2nd Trombone", "trombone", "1+2", "", ""],
        ["Bass Trombone", "trombone", "", "bass", ""],
        ["Bariton T.C.", "baritone", "", "", ""],
        ["Tuba 1/2", "tuba", "1+2", "", ""],
        ["Schlagzeug", "drums", "", "", ""],
        ["Direktion in C", "score", "", "", "c"],
    ])("reads %s", (text, instrument, number, kind, pitch) => {
        expect(parsePartName(text)).toMatchObject({ name: text, instrument, number, kind, pitch })
    })

    it("does not take other texts for parts", () => {
        for (const text of ["Alte Kameraden", "Carl Teike", "Marsch", "Allegro ma non troppo", "arr. Hans Müller", "", "2", "Kommt ihr Hirten"]) expect(parsePartName(text), text).toBeUndefined()
        expect(parsePartName("Dieses Stück wurde für zwei Trompeten und eine kleine Besetzung geschrieben")).toBeUndefined()
    })

    it("drops page numbers", () => {
        for (const text of ["1st Trumpet - 2 -", "1st Trumpet, page 2", "- 2 - 1st Trumpet", "1st Trumpet – 2"]) expect(parsePartName(text)?.name, text).toBe("1st Trumpet")
        expect(parsePartName("Trumpet 2")?.number).toBe("2")
    })

    it("corrects obvious misreadings", () => {
        expect(parsePartName("2, Flöte")?.name).toBe("2. Flöte")
        expect(parsePartName("Eh Alto Saxophone 1")).toMatchObject({ name: "Eb Alto Saxophone 1", pitch: "es" })
    })

    it("recognizes the same part in another spelling", () => {
        const same = (a: string, b: string) => isSamePart(parsePartName(a)!, parsePartName(b)!)
        expect(same("1st Clarinet in Bb", "Clarinet 1")).toBe(true)
        expect(same("1. Klarinette", "I. Klarinette in B")).toBe(true)
        expect(same("1. Klarinette", "2. Klarinette")).toBe(false)
        expect(same("1. Horn in F", "1. Horn in Es")).toBe(false)
        expect(same("Klarinette", "Bassklarinette")).toBe(false)
        expect(same("Altsaxophon", "Tenorsaxophon")).toBe(false)
    })
})

describe("splitting a collection", () => {
    it("separates texts that stand side by side", () => {
        const words = [...line("2. Klarinette in B", 0.05), ...line("Alte Kameraden", 0.4, 0.045, 0.025), ...line("Carl Teike", 0.8)]
        expect(segmentsOf(words).map((s) => s.text)).toEqual(["2. Klarinette in B", "Alte Kameraden", "Carl Teike"])
    })

    it("joins following pages and leaves out blank ones", () => {
        const title = line("Alte Kameraden", 0.35, 0.04, 0.025)
        expect(
            parts([
                page(line("Direktion"), title), page(line("2", 0.5)), page(line("1. Flöte"), title), BLANK,
                page(line("1. Klarinette in B"), title), page(line("1. Klarinette"), line("2", 0.9)), page(line("2. Klarinette in B"), title),
            ]),
        ).toEqual(["Direktion: 1,2", "1. Flöte: 3", "1. Klarinette in B: 5,6", "2. Klarinette in B: 7"])
    })

    it("does not take a title for a part", () => {
        const title = line("Trumpet Voluntary", 0.3, 0.03, 0.03)
        expect(parts([page(line("Flute"), title), page(line("Oboe"), title), page(line("Horn in F"), title), page(line("Tuba"), title)]).map((p) => p.split(":")[0])).toEqual(["Flute", "Oboe", "Horn in F", "Tuba"])
    })

    it("still names many pages of a single part", () => {
        expect(parts([1, 2, 3, 4].map(() => page(line("1. Trompete"))))).toEqual(["1. Trompete: 1,2,3,4"])
    })

    it("prefers the heading to a hint further down", () => {
        expect(namesOf([page(line("1. Posaune"), line("Solo Tenorhorn", 0.6, 0.2))])[0]?.name).toBe("1. Posaune")
    })

    it("begins with an unnamed part when nothing was found", () => {
        expect(parts([BLANK, page(line("Alte Kameraden")), page()])).toEqual([": 2,3"])
        expect(parts([])).toEqual([])
    })

    it("changes the suggestion", () => {
        const pages = suggestParts([page(line("1. Flöte")), page(), page(line("Oboe")), page()], (part) => part.german)
        const shape = (p: typeof pages) => partsOf(p).map((x) => `${x.name}:${x.pages.join("")}`).join(" ")
        expect(shape(pages)).toBe("1. Flöte:01 Oboe:23")
        expect(shape(toggleStart(pages, 1))).toBe("1. Flöte:0 :1 Oboe:23")
        expect(shape(toggleStart(pages, 2))).toBe("1. Flöte:0123")
        expect(shape(toggleStart(pages, 0))).toBe(shape(pages))
        expect(shape(toggleSkipped(pages, 1))).toBe("1. Flöte:0 Oboe:23")
        expect(shape(toggleSkipped(pages, 0))).toBe("1. Flöte:1 Oboe:23")
        expect(shape(toggleSkipped(toggleSkipped(pages, 3), 2))).toBe("1. Flöte:01")
        expect(shape(toggleSkipped(toggleSkipped(pages, 1), 1))).toBe(shape(pages))
    })
})
