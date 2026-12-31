import { describe, expect, it } from "vitest"
import { extraSpace, zoomFor } from "./pageLayout"

describe("pages of read notes", () => {
    it("show as much as an A4 sheet on a tablet and stay readable on a phone", () => {
        expect(zoomFor(1200, 1697)).toBeCloseTo(1, 2)
        expect(zoomFor(1024, 1366)).toBeCloseTo(0.8, 2)
        expect(zoomFor(390, 780)).toBe(0.6)
        expect(zoomFor(3000, 4000)).toBe(1.6)
    })

    it("are filled down to the last staff", () => {
        expect(extraSpace([{ free: 12, staves: 5 }, { free: 8, staves: 5 }, { free: 60, staves: 3 }])).toEqual([3, 2, 4])
        expect(extraSpace([{ free: 24, staves: 5 }, { free: 60, staves: 3 }])).toEqual([6, 6])
        expect(extraSpace([{ free: 2, staves: 3 }])).toEqual([1])
        expect(extraSpace([{ free: 50, staves: 1 }])).toEqual([0])
        expect(extraSpace([{ free: -1, staves: 4 }, { free: 0, staves: 0 }])).toEqual([0, 0])
    })
})
