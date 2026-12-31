import { expect, it } from "vitest"
import { asPrinted, writtenFor } from "./useScoreTransposition"

it("takes the instrument from the name of the part", () => {
    expect(writtenFor({ partName: "2. Klarinette in B" })).toBe("bb")
    expect(writtenFor({ partName: "Alto Saxophone Eb" })).toBe("eb")
    expect(writtenFor({ partName: "1. Horn in F" })).toBe("f")
    expect(writtenFor({ partName: "Flöte" })).toBe("concert")
    expect(writtenFor(undefined)).toBe("concert")
    expect(asPrinted("bb")).toEqual({ from: "bb", to: "bb", octave: 0 })
})
