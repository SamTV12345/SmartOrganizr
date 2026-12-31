import { beforeEach, describe, expect, it } from "vitest"
import { readTransposition, writtenFor } from "./useScoreTransposition"

describe("transposition of a sheet", () => {
    beforeEach(() => window.localStorage.clear())

    it("takes the instrument from the name of the part", () => {
        expect(writtenFor("2. Klarinette in B")).toBe("bb")
        expect(writtenFor("Alto Saxophone Eb")).toBe("eb")
        expect(writtenFor("1. Horn in F")).toBe("f")
        expect(writtenFor("Flöte")).toBe("concert")
        expect(writtenFor(undefined)).toBe("concert")
    })

    it("shows a part as printed until something is chosen", () => {
        expect(readTransposition("part:c:s:p", "bb")).toEqual({ from: "bb", to: "bb", octave: 0 })
        window.localStorage.setItem("smartorganizr.score.transposition.part:c:s:p", JSON.stringify({ from: "bb", to: "eb", octave: 1 }))
        expect(readTransposition("part:c:s:p", "bb")).toEqual({ from: "bb", to: "eb", octave: 1 })
        expect(readTransposition(undefined, "f").to).toBe("f")
    })
})
