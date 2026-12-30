import { describe, expect, it } from "vitest"
import { canRequestSubstitute, isSubstitutePath, substitutePartUrl, substituteTokenFromPath } from "./Substitutes"

describe("substitute helpers", () => {
    it("reads the token only from the public path", () => {
        expect(substituteTokenFromPath("/ui/substitute/abc123")).toBe("abc123")
        expect(substituteTokenFromPath("/ui/substitute/abc123/")).toBe("abc123")
        expect(substituteTokenFromPath("/ui/substitute/")).toBeUndefined()
        expect(substituteTokenFromPath("/ui/clubs/substitute/abc")).toBeUndefined()
    })

    it("recognizes the public path even without a token", () => {
        expect(isSubstitutePath("/ui/substitute")).toBe(true)
        expect(isSubstitutePath("/ui/substitute/x")).toBe(true)
        expect(isSubstitutePath("/ui/substitutes")).toBe(false)
        expect(isSubstitutePath("/ui/dashboard")).toBe(false)
    })

    it("allows requests only for upcoming, active events", () => {
        const now = Date.parse("2027-01-01T12:00:00Z")
        expect(canRequestSubstitute({ startDate: "2027-01-01T13:00:00Z", cancelled: false }, now)).toBe(true)
        expect(canRequestSubstitute({ startDate: "2027-01-01T13:00:00Z", cancelled: true }, now)).toBe(false)
        expect(canRequestSubstitute({ startDate: "2027-01-01T11:00:00Z", cancelled: false }, now)).toBe(false)
    })

    it("escapes both parts of the pdf url", () => {
        expect(substitutePartUrl("https://x/api", "a/b", "c?d")).toBe("https://x/api/public/substitutes/a%2Fb/parts/c%3Fd/pdf")
    })
})
