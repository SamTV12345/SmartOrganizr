import { beforeEach, describe, expect, it } from "vitest"
import { clearOfflineData } from "@/src/offline/offlineDb"
import { loadView, saveView, type SheetView } from "./sheetViews"

const offline = async () => {
    throw new Error("offline")
}
const forEflat: SheetView = { from: "bb", to: "eb", octave: 0, readNotes: true }

describe("view of a sheet", () => {
    beforeEach(async () => {
        await clearOfflineData()
        window.localStorage.clear()
    })

    it("comes from the server and stays for use without network", async () => {
        expect(await loadView("n", async () => undefined)).toBeUndefined()
        expect(await loadView("n", async () => forEflat)).toEqual(forEflat)
        expect(await loadView("n", offline)).toEqual(forEflat)
    })

    it("keeps a change that has not been sent", async () => {
        await saveView("n", { ...forEflat, octave: 1 })
        expect(await loadView("n", async () => forEflat)).toEqual({ ...forEflat, octave: 1 })
    })

    it("takes over what older versions kept in the browser", async () => {
        const old = "smartorganizr.score.transposition.n"
        window.localStorage.setItem(old, JSON.stringify({ from: "bb", to: "eb", octave: 0 }))
        expect(await loadView("n", async () => undefined)).toEqual(forEflat)
        expect(window.localStorage.getItem(old)).toBeNull()
        expect(await loadView("n", offline)).toEqual(forEflat)

        window.localStorage.setItem(old, JSON.stringify({ from: "f", to: "f", octave: 0 }))
        expect(await loadView("m", async () => undefined)).toBeUndefined()
        await clearOfflineData()
        expect(await loadView("n", async () => forEflat)).toEqual(forEflat) // the server knows better
    })
})
