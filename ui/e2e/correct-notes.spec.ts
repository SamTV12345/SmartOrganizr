import { test, expect, type ApiMock } from "./fixtures";
import { readFileSync } from "node:fs";
import type { Page } from "@playwright/test";

// Correcting notes that were read from photos, and listening to them.

const NOTE_ID = "note-read-1";

const note = (step: string, octave: number) =>
    `<note><pitch><step>${step}</step><octave>${octave}</octave></pitch><duration>1</duration><voice>1</voice><type>quarter</type></note>`;
const score = (measures: number) => {
    const start = `<attributes><divisions>1</divisions><key><fifths>0</fifths></key><time><beats>4</beats><beat-type>4</beat-type></time><clef><sign>G</sign><line>2</line></clef></attributes>`;
    const bars = Array.from({ length: measures }, (_, i) => `<measure number="${i + 1}">${i === 0 ? start : ""}${note("F", 4) + note("A", 4) + note("F", 4) + note("C", 5)}</measure>`);
    return `<?xml version="1.0"?><score-partwise version="4.0"><part-list><score-part id="P1"><part-name>1</part-name></score-part></part-list><part id="P1">${bars.join("")}</part></score-partwise>`;
};

/** Answers like the server: what is saved comes back. */
const mockPiece = async (page: Page, api: ApiMock, measures = 4) => {
    const server = { musicXml: score(measures), saves: 0, reads: 0, failing: false };
    api.json(`/v1/elements/notes/${NOTE_ID}`, {
        currentNote: { id: NOTE_ID, name: "Alte Kameraden", type: "note", numberOfPages: 1, pdfAvailable: false, author: { id: "a", name: "Carl Teike" } },
        index: 0,
    });
    await page.route(`**/api/v1/elements/notes/${NOTE_ID}/score`, async (route) => {
        const method = route.request().method();
        if (method === "GET") return route.fulfill({ json: { available: true, status: "DONE", musicXml: server.musicXml } });
        if (method === "POST") {
            server.reads++;
            return route.fulfill({ status: 202 });
        }
        if (server.failing) return route.fulfill({ status: 500 });
        server.musicXml = route.request().postDataJSON().musicXml;
        server.saves++;
        return route.fulfill({ status: 204 });
    });
    return server;
};

/** The notes on the server, like "F4 A4 F#4 C5". */
const saved = (xml: string) =>
    [...xml.matchAll(/<note>.*?<\/note>/g)]
        .slice(0, 5)
        .map(([n]) => (/<rest/.test(n) ? "r" : /<step>(.)/.exec(n)![1] + ({ "1": "#", "-1": "b" }[/<alter>(.*?)</.exec(n)?.[1] ?? ""] ?? "") + /<octave>(.)/.exec(n)![1]))
        .join(" ");

const head = (page: Page, index: number) => page.locator(".vf-stavenote .vf-notehead").nth(index);
const tool = (page: Page, name: string) => page.getByRole("region", { name: "Noten korrigieren" }).getByRole("button", { name, exact: true });
const correct = async (page: Page) => {
    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await expect(head(page, 0)).toBeVisible();
    await page.getByRole("button", { name: "Korrigieren" }).click();
};
const tap = async (page: Page, index: number) => {
    await head(page, index).scrollIntoViewIfNeeded();
    await expect(async () => {
        const box = (await head(page, index).boundingBox())!;
        // A finger does not hit exactly.
        await page.mouse.click(box.x + box.width / 2 + 6, box.y + box.height / 2 + 6);
        await expect(page.locator(".score-selected")).toHaveCount(1, { timeout: 500 });
    }).toPass();
};

test.use({ locale: "de-DE" });

for (const viewport of [{ width: 390, height: 844 }, { width: 1280, height: 900 }]) {
    test(`a wrong note is tapped and corrected (${viewport.width} px)`, async ({ page, api }) => {
        await page.setViewportSize(viewport);
        const server = await mockPiece(page, api);
        await correct(page);
        await expect(page.getByText("Tippe eine Note an")).toBeVisible();
        await tap(page, 1);
        await expect(page.getByText("Takt 1", { exact: true })).toBeVisible();
        await expect(page.locator(".score-selected")).toHaveCSS("fill", "rgb(194, 65, 12)");

        await tool(page, "Höher").click();
        await expect(page.getByText("Gespeichert", { exact: true })).toBeVisible();
        expect(saved(server.musicXml)).toBe("F4 B4 F4 C5 F4");

        // A sharp counts until the end of the measure, like on paper.
        await tap(page, 0);
        await tool(page, "Kreuz").click();
        await expect(tool(page, "Kreuz")).toHaveAttribute("aria-pressed", "true");
        await expect.poll(() => saved(server.musicXml)).toBe("F#4 B4 F#4 C5 F4");
        await expect(page.locator(".vf-stavenote .vf-accidental, .vf-stavenote .vf-modifiers path")).toHaveCount(1);

        // Nothing sticks out of the tools or lies outside the screen.
        const tools = (await page.getByRole("region", { name: "Noten korrigieren" }).boundingBox())!;
        for (const button of await page.getByRole("region", { name: "Noten korrigieren" }).getByRole("button").all()) {
            const box = (await button.boundingBox())!;
            expect(box.x).toBeGreaterThanOrEqual(tools.x);
            expect(box.x + box.width).toBeLessThanOrEqual(tools.x + tools.width);
            expect(box.width).toBeGreaterThanOrEqual(36);
        }

        await tool(page, "Fertig").click();
        await expect(page.locator(".score-selected")).toHaveCount(0);
        await page.reload();
        await expect(page.locator(".vf-stavenote .vf-accidental, .vf-stavenote .vf-modifiers path")).toHaveCount(1);
    });
}

test("lengths, rests, inserting, deleting and undoing", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    await tap(page, 1);
    await tool(page, "Achtel").click();
    await expect(page.getByText("Takt 1: 1/8 zu kurz")).toBeVisible();
    await tool(page, "Note einfügen").click();
    await expect(page.getByText("Takt 1", { exact: true })).toBeVisible();
    await expect(page.locator(".vf-stavenote")).toHaveCount(17);
    await tool(page, "Pause").click();
    await expect.poll(() => saved(server.musicXml)).toBe("F4 A4 r F4 C5");
    await tool(page, "Löschen").click();
    await tool(page, "Halbe").click();
    await expect(page.getByText("Takt 1: 1/8 zu lang")).toBeVisible();
    for (let i = 0; i < 5; i++) await tool(page, "Rückgängig").click();
    await expect(tool(page, "Rückgängig")).toBeDisabled();
    await expect(page.getByText("Gespeichert", { exact: true })).toBeVisible();
    expect(server.musicXml).toBe(score(4));
});

test("arrow keys choose and move notes", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    for (const key of ["ArrowRight", "ArrowRight", "ArrowDown", "ArrowRight", "ArrowUp", "ArrowUp"]) await page.keyboard.press(key);
    await expect.poll(() => saved(server.musicXml)).toBe("F4 G4 A4 C5 F4");
    await page.keyboard.press("Control+z");
    await expect.poll(() => saved(server.musicXml)).toBe("F4 G4 G4 C5 F4");
});

test("the key applies to the whole piece", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    await tap(page, 0);
    await tool(page, "Ein Kreuz mehr oder ein B weniger").click();
    await expect.poll(() => saved(server.musicXml)).toBe("F#4 A4 F#4 C5 F#4");
    await expect(page.getByText("1 ♯")).toBeVisible();
});

test("a correction right before leaving is not lost", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    await tap(page, 1);
    await tool(page, "Höher").click();
    await page.getByRole("button", { name: "Spielen" }).click();
    await expect.poll(() => saved(server.musicXml)).toBe("F4 B4 F4 C5 F4");
});

test("a failed save is told and can be repeated", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    await tap(page, 1);
    server.failing = true;
    await tool(page, "Höher").click();
    await expect(page.getByRole("alert").filter({ hasText: "Nicht gespeichert" })).toBeVisible();
    server.failing = false;
    await tool(page, "Erneut versuchen").click();
    await expect(page.getByText("Gespeichert", { exact: true })).toBeVisible();
    expect(saved(server.musicXml)).toBe("F4 B4 F4 C5 F4");
});

test("reading again asks before it discards corrections", async ({ page, api }) => {
    const server = await mockPiece(page, api);
    await correct(page);
    await tap(page, 1);
    await tool(page, "Höher").click();
    await expect(page.getByText("Gespeichert", { exact: true })).toBeVisible();
    await tool(page, "Fertig").click();
    const photo = { name: "a.png", mimeType: "image/png", buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64") };
    await page.getByLabel("Fotos auswählen").setInputFiles(photo);
    const dialog = page.getByRole("alertdialog", { name: "Korrigierte Noten überschreiben?" });
    await dialog.getByRole("button", { name: "Abbrechen" }).click();
    await expect(dialog).toBeHidden();
    expect(server.reads).toBe(0);
    await page.getByLabel("Fotos auswählen").setInputFiles(photo);
    await dialog.getByRole("button", { name: "Neu lesen" }).click();
    await expect.poll(() => server.reads).toBe(1);
});

test("the notes are played, marked and repeated", async ({ page, api }) => {
    await mockPiece(page, api);
    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await expect(head(page, 0)).toBeVisible();
    await page.getByRole("button", { name: "Anhören" }).click();
    const set = async (label: string, value: string) => {
        await page.getByLabel(label).fill(value);
        await page.getByLabel(label).press("Enter");
    };
    await set("Schläge pro Minute", "240");
    await set("Von Takt", "2");
    await set("Bis Takt", "2");
    await page.getByRole("button", { name: "Abspielen" }).click();
    // The count-in takes a second; nothing is marked until then.
    await expect(page.locator(".score-playing")).toHaveCount(0);
    const playing = () => page.locator(".vf-stavenote .vf-notehead").evaluateAll((all) => all.findIndex((e) => e.classList.contains("score-playing")));
    const seen = new Set<number>();
    await expect.poll(async () => { seen.add(await playing()); return seen.has(7); }, { intervals: [40] }).toBe(true);
    seen.delete(-1);
    expect(Math.min(...seen)).toBeGreaterThanOrEqual(4);
    expect(Math.max(...seen)).toBe(7);
    // The end of the section is the end.
    await expect(page.getByRole("button", { name: "Abspielen" })).toBeVisible();
    await expect(page.locator(".score-playing")).toHaveCount(0);

    await page.getByRole("checkbox", { name: "Wiederholen" }).check();
    await page.getByRole("button", { name: "Abspielen" }).click();
    await page.waitForTimeout(3500); // count-in and more than two rounds
    await expect(page.getByRole("button", { name: "Stopp" })).toBeVisible();
    await page.getByRole("button", { name: "Stopp" }).click();
    await expect(page.locator(".score-playing")).toHaveCount(0);
});

test("in the play mode the pages turn with the music", async ({ page, api }) => {
    await page.setViewportSize({ width: 768, height: 1024 });
    await mockPiece(page, api, 120);
    await page.goto(`/ui/play/note/${NOTE_ID}`);
    const status = page.getByTestId("player-status");
    await expect(status).toHaveText(/Seite 1\/[2-9]/);
    const close = page.getByRole("button", { name: "Schließen" }).first();
    await expect(close).toBeHidden();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Noten anhören" }).click();
    const panel = page.getByRole("dialog", { name: "Noten anhören" });
    await panel.getByRole("checkbox", { name: "Einzählen" }).uncheck();
    await panel.getByLabel("Von Takt").fill("120");
    await panel.getByLabel("Von Takt").press("Enter");
    await panel.getByRole("button", { name: "Abspielen" }).click();
    await expect(page.locator(".score-playing:visible")).toHaveCount(1);
    await expect(status).not.toHaveText(/Seite 1\//);
    await panel.getByRole("button", { name: "Schließen" }).click();
    await expect(panel).toBeHidden();
    await expect(page.locator(".score-playing:visible")).toHaveCount(1);
});

test("the notes are saved for MuseScore the way they are shown", async ({ page, api }) => {
    await mockPiece(page, api);
    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await expect(head(page, 0)).toBeVisible();
    await page.getByRole("button", { name: "Transponieren" }).click();
    await page.getByRole("group", { name: "Du spielst" }).getByRole("button", { name: "B", exact: true }).click();

    const waiting = page.waitForEvent("download");
    await page.getByRole("button", { name: "Exportieren" }).click();
    const file = await waiting;
    expect(file.suggestedFilename()).toBe("Alte Kameraden (B).musicxml");
    const xml = readFileSync(await file.path(), "utf8");
    expect(xml).toContain("<work-title>Alte Kameraden</work-title>");
    expect(saved(xml)).toBe("G4 B4 G4 D5 G4");
    expect(xml).toContain("<chromatic>-2</chromatic>");
});
