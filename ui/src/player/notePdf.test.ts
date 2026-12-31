import { describe, expect, it } from "vitest"
import { notesUrl, parsePdfKey, pdfKey, playPath } from "./notePdf"

describe("pdf keys", () => {
    it("keeps bare note ids (compatible with existing offline copies)", () => {
        expect(pdfKey({ kind: "note", noteId: "n1" })).toBe("n1")
        expect(parsePdfKey("n1")).toEqual({ kind: "note", noteId: "n1" })
    })

    it("round-trips club parts", () => {
        const ref = { kind: "part", clubId: "c", scoreId: "s", partId: "p" } as const
        expect(pdfKey(ref)).toBe("part:c:s:p")
        expect(parsePdfKey(pdfKey(ref))).toEqual(ref)
    })

    it("rejects malformed keys", () => {
        expect(parsePdfKey("")).toBeUndefined()
        expect(parsePdfKey("part:c:s")).toBeUndefined()
    })

    it("leads to the notes and the play mode of a sheet", () => {
        expect(notesUrl("n1")).toMatch(/\/v1\/elements\/notes\/n1\/score$/)
        expect(notesUrl("part:c:s:p")).toMatch(/\/v1\/clubs\/c\/scores\/s\/parts\/p\/notes$/)
        expect(playPath("n1")).toBe("/play/note/n1")
        expect(playPath("part:c:s:p")).toBe("/play/part/c/s/p")
    })
})
