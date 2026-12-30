import { describe, expect, it } from "vitest"
import type { RehearsalHint } from "@/src/api/types"
import { buildPieceOptions, formatBars, movedIds, parseBars, pieceKey, visibleHints } from "./RehearsalPrep"

const hint = (id: string, forMe = true): RehearsalHint => ({
    id, title: id, text: "", position: 0, forMe, practiced: false,
})

describe("buildPieceOptions", () => {
    it("lists the program first and does not repeat its scores in the archive", () => {
        const options = buildPieceOptions(
            [{ title: "Abel Tasman", scoreId: "s1" }, { title: "Zugabe" }, { title: "Zugabe" }, { title: " " }],
            [{ id: "s1", title: "Abel Tasman" }, { id: "s2", title: "Florentiner" }],
        )
        expect(options.program.map((o) => o.key)).toEqual(["score:s1", "title:Zugabe"])
        expect(options.archive).toEqual([{ key: "score:s2", title: "Florentiner", scoreId: "s2" }])
    })
    it("has no key for an empty piece", () => {
        expect(pieceKey({ title: "" })).toBe("")
    })
})

describe("bars", () => {
    it("accepts nothing, one bar or a range", () => {
        expect(parseBars("", "")).toEqual({ from: undefined, to: undefined })
        expect(parseBars("40", "")).toEqual({ from: 40, to: undefined })
        expect(parseBars("40", "64")).toEqual({ from: 40, to: 64 })
    })
    it("rejects reversed, incomplete and nonsensical bars", () => {
        for (const [from, to] of [["64", "40"], ["", "40"], ["0", "4"], ["1.5", ""], ["-1", ""], ["1", "10000"]]) {
            expect(parseBars(from, to)).toBeUndefined()
        }
    })
    it("formats", () => {
        expect(formatBars(40, 64)).toBe("40–64")
        expect(formatBars(40, 40)).toBe("40")
        expect(formatBars(40, null)).toBe("40")
        expect(formatBars(null, null)).toBe("")
    })
})

describe("hint list", () => {
    it("hides other sections unless all are requested", () => {
        const hints = [hint("a"), hint("b", false)]
        expect(visibleHints(hints, false).map((h) => h.id)).toEqual(["a"])
        expect(visibleHints(hints, true)).toHaveLength(2)
    })
    it("moves within bounds", () => {
        const hints = [hint("a"), hint("b"), hint("c")]
        expect(movedIds(hints, 0, 1)).toEqual(["b", "a", "c"])
        expect(movedIds(hints, 0, -1)).toEqual(["a", "b", "c"])
    })
})
