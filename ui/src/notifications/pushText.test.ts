import { readFileSync } from "node:fs"
import { beforeAll, describe, expect, it, vi } from "vitest"

type PushText = (data: Record<string, string>) => { title: string; body: string }
let pushText: PushText

// The file belongs to the service worker, so it is run here as one.
beforeAll(() => {
    const worker = { addEventListener: vi.fn() } as unknown as { pushText: PushText }
    new Function("self", readFileSync("public/push.js", "utf8"))(worker)
    pushText = worker.pushText
})

const event = { language: "de", type: "club_event_created", text: "Probe", club: "Musikverein Bous", location: "Probelokal", start: new Date(2027, 0, 7, 19, 30).toISOString() }

describe("texts of push notifications", () => {
    it("names event, time, place and club", () => {
        expect(pushText(event)).toEqual({ title: "Neuer Termin: Probe", body: "Do., 7. Jan., 19:30 · Probelokal\nMusikverein Bous" })
        expect(pushText({ ...event, language: "en" }).title).toBe("New event: Probe")
        expect(pushText({ ...event, language: "en" }).body).toContain("Thu, Jan 7")
    })

    it.each([
        [{ type: "club_event_updated", change: "moved" }, "Verschoben: Probe"],
        [{ type: "club_event_updated", change: "relocated" }, "Neuer Ort: Probe"],
        [{ type: "club_event_created", change: "reinstated" }, "Findet doch statt: Probe"],
        [{ type: "club_event_cancelled" }, "Abgesagt: Probe"],
        [{ type: "club_event_reminder" }, "Kommst du? Probe"],
    ])("says what happened: %o", (data, title) => {
        expect(pushText({ ...event, ...data }).title).toBe(title)
    })

    it("shows who wrote a message", () => {
        expect(pushText({ language: "de", type: "message", sender: "Erika Muster", text: "Bis später!" })).toEqual({ title: "Erika Muster", body: "Bis später!" })
        expect(pushText({ language: "de", type: "message" })).toEqual({ title: "Neue Nachricht", body: "" })
    })

    it("copes with missing details and special letters", () => {
        expect(pushText({ language: "de", type: "club_event_created", text: "$& Probe" })).toEqual({ title: "Neuer Termin: $& Probe", body: "" })
        expect(pushText({})).toEqual({ title: "", body: "" })
    })
})
