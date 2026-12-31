import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";
import type { Page } from "@playwright/test";

// Notes of the club's parts: a manager has them read once, every member transposes them.

const SCORE_ID = "score-1";
const PATH = `/v1/clubs/${CLUB_ID}/scores/${SCORE_ID}`;
const PAGE = `/ui/clubs/${CLUB_ID}/scores/${SCORE_ID}/parts/kl2`;

/** One bar in F major. */
const musicXml = `<?xml version="1.0"?><score-partwise version="4.0"><part-list><score-part id="P1"><part-name>1</part-name></score-part></part-list><part id="P1"><measure number="1"><attributes><divisions>1</divisions><key><fifths>-1</fifths></key><time><beats>4</beats><beat-type>4</beat-type></time><clef><sign>G</sign><line>2</line></clef></attributes>${["F", "A", "G", "F"].map((step) => `<note><pitch><step>${step}</step><octave>4</octave></pitch><duration>1</duration><voice>1</voice><type>quarter</type></note>`).join("")}</measure></part></score-partwise>`;

type Part = { id: string; name: string; hasNotes: boolean; notesStatus: string };

/** An archive that reads as fast as the test wants. */
const mockArchive = async (page: Page, api: ApiMock, role: "LEITER" | "MITGLIED", parts: Part[]) => {
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, { role, can_manage_roles: false, can_invite_members: false, can_manage_events: false, section_write: {} });
    api.json(`/v1/clubs/${CLUB_ID}/members`, []);
    api.json(`/v1/clubs/${CLUB_ID}/sections`, []);
    const score = { id: SCORE_ID, title: "Abel Tasman", composer: "Kees Vlak", partCount: parts.length, createdAt: "2026-11-05T10:00:00Z" };
    api.json(`/v1/clubs/${CLUB_ID}/scores`, [score]);
    const requests: string[] = [];
    const pdf = await page.pdf({ format: "A4" });
    await page.route(`**/api${PATH}**`, (route) => {
        const request = route.request();
        const [, partId, what] = /\/parts\/([^/]+)\/(\w+)$/.exec(new URL(request.url()).pathname) ?? [];
        const part = parts.find((p) => p.id === partId);
        if (!part) return route.fulfill({ json: { ...score, canReadNotes: true, parts: parts.map((p, position) => ({ ...p, scoreId: SCORE_ID, position, sizeBytes: 1000 })) } });
        if (what === "pdf") return route.fulfill({ contentType: "application/pdf", body: pdf });
        requests.push(`${request.method()} ${partId}`);
        if (request.method() === "POST") {
            if (part.id === "broken") return route.fulfill({ status: 500 });
            part.notesStatus = "RUNNING";
            return route.fulfill({ status: 202 });
        }
        return route.fulfill({ json: { available: true, status: part.notesStatus, musicXml: part.hasNotes ? musicXml : undefined } });
    });
    return requests;
};

const notes = (page: Page) => page.getByRole("img", { name: "Noten" });
const flats = (page: Page) => notes(page).locator(".vf-keysignature:visible").first().locator("path").count();

test.use({ locale: "de-DE" });

test("a manager has all parts read at once", async ({ page, api }) => {
    const parts: Part[] = [
        { id: "kl1", name: "1. Klarinette in B", hasNotes: true, notesStatus: "DONE" },
        { id: "kl2", name: "2. Klarinette in B", hasNotes: false, notesStatus: "" },
        { id: "broken", name: "Tuba", hasNotes: false, notesStatus: "" },
        { id: "horn", name: "1. Horn in F", hasNotes: false, notesStatus: "FAILED" },
    ];
    const requests = await mockArchive(page, api, "LEITER", parts);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=notenarchiv`);
    await page.getByTestId("score-item").getByRole("button").first().click();

    await expect(page.getByRole("link", { name: "Noten: 1. Klarinette in B" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Noten lesen: 1. Horn in F" })).toContainText("fehlgeschlagen");
    await page.getByRole("button", { name: "Alle Stimmen lesen" }).click();
    await expect(page.getByText("Nicht übertragen: Tuba")).toBeVisible();
    await expect(page.getByRole("link", { name: "Wird gelesen: 2. Klarinette in B" })).toBeVisible();
    // What is read already stays as it is, and one failure does not stop the rest.
    await expect.poll(() => requests).toEqual(["POST kl2", "POST broken", "POST horn"]);

    // The page notices by itself when the server is done.
    parts[1].notesStatus = "DONE";
    parts[1].hasNotes = true;
    await page.getByRole("link", { name: "Noten: 2. Klarinette in B" }).click();
    await expect(page.getByRole("heading", { name: "2. Klarinette in B" })).toBeVisible();
    await expect(notes(page)).toBeVisible();
    await expect(page.getByRole("button", { name: "Korrigieren" })).toBeVisible();
});

test("a member transposes a part and plays it, but does not change it", async ({ page, api }) => {
    await mockArchive(page, api, "MITGLIED", [{ id: "kl2", name: "2. Klarinette in B", hasNotes: true, notesStatus: "DONE" }]);
    await page.goto(PAGE);
    await expect(notes(page)).toBeVisible();
    await expect(page.getByText("Abel Tasman · Kees Vlak")).toBeVisible();
    for (const name of ["Korrigieren", "Fotos auswählen", "Aus dem PDF lesen", "Noten entfernen"]) {
        await expect(page.getByRole("button", { name })).toHaveCount(0);
    }
    expect(await flats(page)).toBe(1);

    // The name of the part tells what the notes are written for.
    await page.getByRole("button", { name: "Transponieren" }).click();
    await expect(page.getByRole("group", { name: "Noten geschrieben für" }).getByRole("button", { name: "B", exact: true })).toHaveAttribute("aria-pressed", "true");
    await page.getByRole("group", { name: "Du spielst" }).getByRole("button", { name: "Es" }).click();
    await expect.poll(() => flats(page).catch(() => 0)).toBe(0);

    await page.getByRole("button", { name: "Spielen", exact: true }).click();
    await expect(page.getByTestId("player-status")).toHaveText("Abel Tasman – Seite 1/1");
    await expect(page.locator("canvas")).toHaveCount(1);
    // The toolbar hides by itself after a moment; Escape brings it back.
    await expect(page.getByRole("button", { name: "Gelesene Noten zeigen" })).toBeHidden();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Gelesene Noten zeigen" }).click();
    await expect(notes(page).locator("svg:visible")).toHaveCount(1);
    expect(await flats(page).catch(() => 0)).toBe(0);
});

test("a member is told who can have an unread part read", async ({ page, api }) => {
    await mockArchive(page, api, "MITGLIED", [{ id: "kl2", name: "2. Klarinette in B", hasNotes: false, notesStatus: "" }]);
    await page.goto(PAGE);
    await expect(page.getByText("Diese Stimme wurde noch nicht gelesen.", { exact: false })).toBeVisible();
    await page.getByRole("link", { name: "Zum Notenarchiv" }).click();
    await page.getByTestId("score-item").getByRole("button").first().click();
    await expect(page.getByTestId("score-part")).toBeVisible();
    await expect(page.getByRole("link", { name: /Noten/ }).filter({ hasText: "lesen" })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Alle Stimmen lesen" })).toHaveCount(0);
});
