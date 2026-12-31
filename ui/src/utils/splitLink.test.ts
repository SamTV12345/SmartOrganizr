import { describe, expect, it } from "vitest"
import { splitLink } from "./splitLink"

describe("splitLink", () => {
    it("separates the address from the text", () => {
        expect(splitLink("Probe\nhttps://web.konzertmeister.app/appointment/4235991")).toEqual({
            text: "Probe",
            link: "https://web.konzertmeister.app/appointment/4235991",
        })
    })
    it("leaves other texts alone", () => {
        expect(splitLink("Bitte pünktlich")).toEqual({ text: "Bitte pünktlich", link: undefined })
        expect(splitLink(undefined)).toEqual({ text: "", link: undefined })
    })
})
