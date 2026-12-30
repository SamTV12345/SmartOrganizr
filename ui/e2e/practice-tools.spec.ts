import { test, expect, type ApiMock } from "./fixtures";
import type { Page } from "@playwright/test";

// Metronome and tuner in the play mode. Web Audio is real: the clicks are
// recorded as they are scheduled, and the "microphone" is an oscillator.

const CONCERT_ID = "concert-practice-1";

function makePdf(): Buffer {
    const text = "BT /F1 24 Tf 60 780 Td (Seite) Tj ET";
    const page = (contents: number) =>
        `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents ${contents} 0 R >>`;
    const objects = [
        "",
        "<< /Type /Catalog /Pages 2 0 R >>",
        "<< /Type /Pages /Kids [4 0 R 5 0 R] /Count 2 >>",
        "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
        page(6),
        page(6),
        `<< /Length ${text.length} >>\nstream\n${text}\nendstream`,
    ];
    let out = "%PDF-1.4\n";
    const offsets: number[] = [];
    for (let i = 1; i < objects.length; i++) {
        offsets[i] = out.length;
        out += `${i} 0 obj\n${objects[i]}\nendobj\n`;
    }
    const xref = out.length;
    out += `xref\n0 ${objects.length}\n0000000000 65535 f \n`;
    for (let i = 1; i < objects.length; i++) out += `${String(offsets[i]).padStart(10, "0")} 00000 n \n`;
    out += `trailer\n<< /Size ${objects.length} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
    return Buffer.from(out, "latin1");
}

type Tempo = { bpm: number; beatsPerBar: number };
type Server = { tempos: Record<string, Tempo>; puts: ({ key: string } & Tempo)[]; online: boolean };

async function openPlayer(page: Page, api: ApiMock, server: Server) {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/concerts/${CONCERT_ID}`, {
        id: CONCERT_ID,
        title: "Probe",
        noteInConcerts: ["Marsch", "Walzer"].map((name, i) => ({
            placeInConcert: i,
            noteInConcert: { id: `note-${i + 1}`, name, pdfAvailable: true, type: "note" },
        })),
    });
    await page.route("**/api/v1/elements/*/pdf", (route) => route.fulfill({ contentType: "application/pdf", body: makePdf() }));
    await page.route("**/api/v1/note-tempo**", async (route) => {
        if (!server.online) return route.abort("internetdisconnected");
        const req = route.request();
        if (req.method() === "PUT") {
            const { key, bpm, beatsPerBar } = req.postDataJSON();
            server.puts.push({ key, bpm, beatsPerBar });
            server.tempos[key] = { bpm, beatsPerBar };
            return route.fulfill({ status: 204 });
        }
        const key = new URL(req.url()).searchParams.get("key")!;
        return route.fulfill({ json: { key, tempo: server.tempos[key] } });
    });
    await page.addInitScript(() => {
        const clicks: number[] = [];
        Object.assign(window, { clicks });
        const start = OscillatorNode.prototype.start;
        OscillatorNode.prototype.start = function (when?: number) {
            if (when) clicks.push(when);
            return start.call(this, when);
        };
    });
    await page.goto(`/ui/play/concert/${CONCERT_ID}?start=1`);
    await expect(page.getByTestId("player-status")).toHaveText(/Marsch – Stück 1\/2 · Seite 1\/2/);
}

const clicks = (page: Page) => page.evaluate(() => (window as unknown as { clicks: number[] }).clicks);
const openTools = async (page: Page) => {
    const button = page.getByRole("button", { name: "Metronom und Stimmgerät", exact: true });
    if (!(await button.isVisible())) await page.mouse.click(330, 600); // middle tap zone: toolbar
    await button.click();
    await expect(page.getByTestId("practice-panel")).toBeVisible();
};

/** Replaces the microphone by a tone; the tracks stay inspectable. */
const fakeMicrophone = (page: Page, hz: number) =>
    page.addInitScript((frequency) => {
        const tracks: MediaStreamTrack[] = [];
        Object.assign(window, { micTracks: tracks });
        navigator.mediaDevices.getUserMedia = async () => {
            const ctx = new AudioContext();
            const osc = ctx.createOscillator();
            osc.type = "sawtooth";
            osc.frequency.value = frequency;
            const out = ctx.createMediaStreamDestination();
            osc.connect(out);
            osc.start();
            tracks.push(...out.stream.getTracks());
            return out.stream;
        };
    }, hz);

test.describe("practice tools", () => {
    test.use({ viewport: { width: 768, height: 1024 }, locale: "de-DE" });

    test("metronome keeps time across page turns; tempo is saved per piece", async ({ page, api }) => {
        const server: Server = { tempos: { "note-2": { bpm: 180, beatsPerBar: 3 } }, puts: [], online: true };
        await openPlayer(page, api, server);
        await openTools(page);
        const tempo = page.getByRole("textbox", { name: "Schläge pro Minute" });
        await expect(tempo).toHaveValue("100");

        await tempo.fill("239");
        await tempo.press("Enter");
        await page.getByRole("button", { name: "Schneller" }).click();
        await page.getByRole("button", { name: "Mehr Schläge" }).click();
        await expect(tempo).toHaveValue("240");
        // Only the settled value is sent.
        await expect.poll(() => server.puts).toEqual([{ key: "note-1", bpm: 240, beatsPerBar: 5 }]);

        await page.getByRole("button", { name: "Start" }).click();
        await expect(page.getByTestId("beats")).toHaveAttribute("data-beat", /\d/);
        // Pedals keep turning pages and do not press the button used last.
        await page.keyboard.press("Enter");
        await expect(page.getByTestId("player-status")).toHaveText(/Seite 2\/2/);
        await expect(page.getByRole("button", { name: "Stopp" })).toBeVisible();
        await expect.poll(async () => (await clicks(page)).length).toBeGreaterThan(12);
        const times = await clicks(page);
        for (let i = 1; i < times.length; i++) expect(times[i] - times[i - 1]).toBeCloseTo(0.25, 5);

        // Next piece: its own tempo, still running, still visible with the panel closed.
        await page.keyboard.press("PageDown");
        await expect(page.getByTestId("player-status")).toHaveText(/Walzer/);
        await expect(tempo).toHaveValue("180");
        await expect(page.getByTestId("beats-per-bar")).toHaveText("3");
        await page.getByRole("button", { name: "Metronom und Stimmgerät schließen" }).click();
        await expect(page.getByRole("button", { name: "Metronom läuft – öffnen" })).toBeVisible();
        const before = (await clicks(page)).length;
        await expect.poll(async () => (await clicks(page)).length).toBeGreaterThan(before + 2);

        // Leaving the play mode stops it.
        await page.mouse.click(330, 600);
        await page.getByRole("button", { name: "Schließen", exact: true }).click();
        await expect(page.getByTestId("player-status")).toHaveCount(0);
        const after = (await clicks(page)).length;
        await page.waitForTimeout(700);
        expect((await clicks(page)).length).toBe(after);
        expect(server.puts).toHaveLength(1);
    });

    test("tap tempo", async ({ page, api }) => {
        const server: Server = { tempos: {}, puts: [], online: true };
        await openPlayer(page, api, server);
        await openTools(page);
        const box = (await page.getByRole("button", { name: "Tippen" }).boundingBox())!;
        await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
        for (let i = 0; i < 5; i++) {
            await page.mouse.down();
            await page.mouse.up();
            await page.waitForTimeout(400);
        }
        const bpm = Number(await page.getByRole("textbox", { name: "Schläge pro Minute" }).inputValue());
        expect(bpm).toBeGreaterThan(110);
        expect(bpm).toBeLessThan(155);
    });

    test("offline the metronome runs and the tempo is sent later", async ({ page, api }) => {
        const server: Server = { tempos: {}, puts: [], online: false };
        await openPlayer(page, api, server);
        await openTools(page);
        await page.getByRole("button", { name: "Start" }).click();
        await page.getByRole("button", { name: "Schneller" }).click();
        await expect(page.getByText("Tempo bisher nur auf diesem Gerät gespeichert.")).toBeVisible();
        await expect(page.getByTestId("beats")).toHaveAttribute("data-beat", /\d/);

        // Still there after a reload without network.
        await page.reload();
        await expect(page.getByTestId("player-status")).toHaveText(/Marsch/);
        await openTools(page);
        await expect(page.getByRole("textbox", { name: "Schläge pro Minute" })).toHaveValue("101");

        server.online = true;
        await page.evaluate(() => window.dispatchEvent(new Event("online")));
        await expect.poll(() => server.puts).toEqual([{ key: "note-1", bpm: 101, beatsPerBar: 4 }]);
        await expect(page.getByText("Tempo bisher nur auf diesem Gerät gespeichert.")).toHaveCount(0);
    });

    test("tuner names the note, transposes and releases the microphone", async ({ page, api }) => {
        await fakeMicrophone(page, 234.14); // b (B flat 3) at a¹ = 442
        await openPlayer(page, api, { tempos: {}, puts: [], online: true });
        await openTools(page);
        await page.getByRole("button", { name: "Stimmgerät", exact: true }).click();
        await expect(page.getByTestId("tuner-note")).toHaveText("ais / b");
        await expect(page.getByTestId("tuner-cents")).toHaveText("0 Cent");
        await expect(page.getByTestId("practice-panel")).toContainText("stimmt");

        await page.getByRole("button", { name: "B", exact: true }).click();
        await expect(page.getByTestId("tuner-note")).toHaveText("c¹");
        for (let i = 0; i < 7; i++) await page.getByRole("button", { name: "Kammerton tiefer" }).click();
        await expect(page.getByTestId("tuner-a4")).toHaveText("435 Hz");
        await expect(page.getByTestId("tuner-cents")).toHaveText("+28 Cent");
        await expect(page.getByTestId("practice-panel")).toContainText("zu hoch");

        const live = () =>
            page.evaluate(() => (window as unknown as { micTracks: MediaStreamTrack[] }).micTracks.filter((t) => t.readyState === "live").length);
        expect(await live()).toBe(1);
        await page.getByRole("button", { name: "Metronom und Stimmgerät schließen" }).click();
        await expect.poll(live).toBe(0);
    });

    test("tuner explains a refused microphone and tries again", async ({ page, api }) => {
        const failWith = (name: string) =>
            page.evaluate((n) => {
                navigator.mediaDevices.getUserMedia = async () => {
                    throw new DOMException("no", n);
                };
            }, name);
        await openPlayer(page, api, { tempos: {}, puts: [], online: true });
        await failWith("NotAllowedError");
        await openTools(page);
        await page.getByRole("button", { name: "Stimmgerät", exact: true }).click();
        await expect(page.getByRole("alert")).toContainText("Kein Zugriff auf das Mikrofon");
        await failWith("NotFoundError");
        await page.getByRole("button", { name: "Erneut versuchen" }).click();
        await expect(page.getByRole("alert")).toContainText("Kein Mikrofon gefunden");
    });
});
