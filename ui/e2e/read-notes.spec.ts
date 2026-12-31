import { test, expect, mockSheetViews, type ApiMock } from "./fixtures";
import type { Page } from "@playwright/test";

// Notes read from photos: on the page of the piece, in the play mode, transposed and offline.

const NOTE_ID = "note-read-1";

/** A long B flat part in F major, so that it fills several pages. */
const musicXml = (() => {
    const note = (step: string, alter: number, octave: number) =>
        `<note><pitch><step>${step}</step>${alter ? `<alter>${alter}</alter>` : ""}<octave>${octave}</octave></pitch><duration>1</duration><voice>1</voice><type>quarter</type></note>`;
    const bar = note("F", 0, 4) + note("A", 0, 4) + note("B", -1, 4) + note("C", 0, 5);
    const start = `<attributes><divisions>1</divisions><key><fifths>-1</fifths></key><time><beats>4</beats><beat-type>4</beat-type></time><clef><sign>G</sign><line>2</line></clef></attributes>`;
    const measures = Array.from({ length: 120 }, (_, i) => `<measure number="${i + 1}">${i === 0 ? start : ""}${bar}</measure>`);
    return `<?xml version="1.0"?><score-partwise version="4.0"><part-list><score-part id="P1"><part-name>1</part-name></score-part></part-list><part id="P1">${measures.join("")}</part></score-partwise>`;
})();

const PDF = "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF";

const mockPiece = async (page: Page, api: ApiMock, pdfAvailable: boolean) => {
    const currentNote = { id: NOTE_ID, name: "Alte Kameraden", type: "note", numberOfPages: 1, pdfAvailable, author: { id: "a", name: "Carl Teike" } };
    api.json(`/v1/elements/notes/${NOTE_ID}`, { currentNote, index: 0 });
    api.json(`/v1/elements/notes/${NOTE_ID}/score`, { available: true, status: "DONE", musicXml });
    await mockSheetViews(page);
    await page.route(`**/api/v1/elements/${NOTE_ID}/pdf`, (route) => route.fulfill({ contentType: "application/pdf", body: PDF }));
};

const status = (page: Page) => page.getByTestId("player-status");
const notes = (page: Page) => page.getByRole("img", { name: "Noten" });
const flats = (page: Page) => notes(page).locator(".vf-keysignature:visible").first().locator("path").count();
/** Forgets everything the browser knows, as if the player used another device. */
const changeDevice = (page: Page) =>
    page.evaluate(async () => {
        localStorage.clear();
        for (const { name } of await indexedDB.databases()) indexedDB.deleteDatabase(name!);
    });
/** The toolbar shows briefly at the start and hides by itself; after that Escape brings it back. */
const openMenu = async (page: Page) => {
    const close = page.getByRole("button", { name: "Schließen" }).first();
    await expect(close).toBeHidden();
    await page.keyboard.press("Escape");
    await expect(close).toBeVisible();
};

test.use({ viewport: { width: 768, height: 1024 }, locale: "de-DE" });

test("read notes are played page by page without a PDF", async ({ page, api }) => {
    await mockPiece(page, api, false);
    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await page.getByRole("button", { name: "Spielen" }).click();

    await expect(status(page)).toHaveText(/Alte Kameraden – Seite 1\/[2-9]/);
    const shown = notes(page).locator("svg:visible");
    await expect(shown).toHaveCount(1);
    const first = await shown.getAttribute("id");
    const box = (await shown.boundingBox())!;
    expect(box.width).toBeLessThanOrEqual(768);
    expect(box.height).toBeLessThanOrEqual(1024);

    await page.keyboard.press("PageDown");
    await expect(status(page)).toHaveText(/Seite 2\//);
    await expect(shown).toHaveCount(1);
    expect(await shown.getAttribute("id")).not.toBe(first);
    await page.keyboard.press("PageUp");
    await expect(status(page)).toHaveText(/Seite 1\//);

    // Larger notes need more pages.
    const pages = Number((await status(page).textContent())!.split("/")[1]);
    await openMenu(page);
    await page.getByRole("button", { name: "Transponieren und Größe" }).click();
    for (let i = 0; i < 4; i++) await page.getByRole("button", { name: "Größer", exact: true }).click();
    await expect.poll(async () => Number((await status(page).textContent())!.split("/")[1])).toBeGreaterThan(pages);

    // In landscape two pages stand side by side.
    await page.setViewportSize({ width: 1280, height: 720 });
    await expect(shown).toHaveCount(2);
});

test("an E flat player gets the B flat part transposed and keeps the choice", async ({ page, api }) => {
    await mockPiece(page, api, false);
    await page.goto(`/ui/play/note/${NOTE_ID}`);
    await expect(notes(page).locator("svg:visible")).toHaveCount(1);
    expect(await flats(page)).toBe(1);

    await openMenu(page);
    await page.getByRole("button", { name: "Transponieren und Größe" }).click();
    const panel = page.getByRole("dialog", { name: "Transponieren und Größe" });
    await panel.getByRole("group", { name: "Noten geschrieben für" }).getByRole("button", { name: "B", exact: true }).click();
    await panel.getByRole("group", { name: "Du spielst" }).getByRole("button", { name: "Es" }).click();
    // F major for a B flat instrument is C major for an E flat one: no signs left.
    await expect.poll(() => flats(page).catch(() => 0)).toBe(0);

    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await expect(page.getByText(/Transponiert für dein Instrument/)).toBeVisible();
    const eFlat = page.getByRole("group", { name: "Du spielst" }).getByRole("button", { name: "Es" });
    await expect(eFlat).toHaveAttribute("aria-pressed", "true");

    await changeDevice(page);
    await page.goto(`/ui/noteManagement/notes/${NOTE_ID}`);
    await expect(eFlat).toHaveAttribute("aria-pressed", "true");
});

for (const [name, width, height, pages] of [["upright", 1024, 1366, 1], ["sideways", 1366, 1024, 2]] as const) {
    test(`a tablet held ${name} is filled with ${pages === 1 ? "a whole sheet" : "two sheets"}`, async ({ page, api }) => {
        await page.setViewportSize({ width, height });
        await mockPiece(page, api, false);
        await page.goto(`/ui/play/note/${NOTE_ID}`);
        const shown = notes(page).locator("svg:visible");
        await expect(shown).toHaveCount(pages);
        const staves = shown.first().locator(".vf-clef");
        expect(await staves.count()).toBeGreaterThanOrEqual(8);
        const last = (await staves.last().boundingBox())!;
        expect(last.y + last.height).toBeGreaterThan(0.93 * height);
        expect(last.y + last.height).toBeLessThanOrEqual(height);
    });
}

test("with a PDF the original comes first and the read notes are one tap away", async ({ page, api }) => {
    await mockPiece(page, api, true);
    await page.goto(`/ui/play/note/${NOTE_ID}`);
    await expect(page.locator("canvas")).toHaveCount(1);
    await expect(notes(page)).toHaveCount(0);

    await openMenu(page);
    await page.getByRole("button", { name: "Gelesene Noten zeigen" }).click();
    await expect(notes(page).locator("svg:visible")).toHaveCount(1);
    await expect(page.locator("canvas")).toHaveCount(0);
    // Drawings would not fit notes that flow differently on every screen.
    await expect(page.getByRole("button", { name: "Anmerkungen" })).toHaveCount(0);

    await changeDevice(page);
    await page.reload();
    await expect(notes(page).locator("svg:visible")).toHaveCount(1);
    await openMenu(page);
    await page.getByRole("button", { name: "Original (PDF) zeigen" }).click();
    await expect(page.locator("canvas")).toHaveCount(1);
    await expect(page.getByRole("button", { name: "Anmerkungen" })).toBeVisible();
});

test("read notes saved for offline use are there without network", async ({ page, api, context }) => {
    await mockPiece(page, api, false);
    await page.goto(`/ui/play/note/${NOTE_ID}`);
    await expect(status(page)).toHaveText(/Seite 1\/[2-9]/);
    await openMenu(page);
    await page.getByRole("button", { name: "Für offline speichern" }).click();
    await expect(page.getByRole("button", { name: "Offline verfügbar" })).toBeVisible();

    await context.route("**/api/**", (route) => route.abort("internetdisconnected"));
    await page.reload();
    await expect(status(page)).toHaveText(/Alte Kameraden – Seite 1\/[2-9]/, { timeout: 20_000 });
    await expect(notes(page).locator("svg:visible")).toHaveCount(1);
});
