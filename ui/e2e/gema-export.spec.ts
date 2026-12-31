import { readFile } from "node:fs/promises";
import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";

test.use({ locale: "de-DE" });

const EVENT_ID = "event-e2e-1";
const EVENT_URL = `/v1/clubs/${CLUB_ID}/events/${EVENT_ID}`;

const work = (position: number, title: string, patch: Record<string, unknown> = {}) => ({
    entryId: `entry-${position}`,
    position,
    title,
    composer: null,
    arranger: null,
    durationMinutes: null,
    source: "none",
    missing: ["composer", "arranger", "duration"],
    ...patch,
});

function mocks(api: ApiMock, works: ReturnType<typeof work>[], canManage = true) {
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, {
        role: canManage ? "LEITER" : "MITGLIED",
        can_manage_roles: canManage,
        can_invite_members: canManage,
        can_manage_events: canManage,
        section_write: {},
    });
    api.json(`/v1/clubs/${CLUB_ID}/members`, []);
    api.json(`/v1/clubs/${CLUB_ID}/sections`, []);
    api.json(`/v1/clubs/${CLUB_ID}/events`, [
        { id: EVENT_ID, clubId: CLUB_ID, summary: "Sommerkonzert", eventType: "CONCERT", startDate: "2026-08-01T18:00:00Z" },
    ]);
    api.json(`${EVENT_URL}/program`, works.map((w) => ({ id: w.entryId, title: w.title, position: w.position - 1 })));
    api.json(`${EVENT_URL}/program/gema`, {
        clubName: "E2E Musikverein",
        eventName: "Sommerkonzert",
        date: "2026-08-01T18:00:00Z",
        location: "Stadthalle",
        works,
    });
}

const twoWorks = [
    work(1, "Abel Tasman", { composer: "Kees Vlak", durationMinutes: 7, source: "score", missing: ["arranger"] }),
    work(2, "Zugabe; laut"),
];

async function openEvent(page: import("@playwright/test").Page) {
    await page.goto(`/ui/clubs/${CLUB_ID}?section=programm`);
    await page.getByTestId(`program-event-toggle-${EVENT_ID}`).click({ timeout: 15_000 });
    await expect(page.getByTestId("program-editor")).toBeVisible();
}

test("marks gaps, fills them locally and downloads the CSV", async ({ page, api }) => {
    mocks(api, twoWorks);
    const writes: string[] = [];
    page.on("request", (r) => {
        if (r.url().includes(`/clubs/${CLUB_ID}/`) && r.method() !== "GET") writes.push(r.url());
    });
    await openEvent(page);
    await page.getByTestId("program-gema").click();

    await expect(page.getByTestId("gema-row")).toHaveCount(2);
    await expect(page.getByTestId("gema-gaps")).toContainText("4 Angaben fehlen");
    const composer = page.getByTestId("gema-composer").nth(1);
    await expect(composer).toHaveAttribute("data-missing", "true");
    await composer.fill("=Muster");
    await expect(composer).toHaveAttribute("data-missing", "false");
    await expect(page.getByTestId("gema-gaps")).toContainText("3 Angaben fehlen");

    const [download] = await Promise.all([page.waitForEvent("download"), page.getByTestId("gema-csv").click()]);
    expect(download.suggestedFilename()).toBe("Werkliste_Sommerkonzert_2026-08-01.csv");
    expect(await readFile(await download.path(), "utf8")).toBe(
        "\uFEFFVerein;E2E Musikverein\r\nVeranstaltung;Sommerkonzert\r\nDatum;01.08.2026\r\nOrt;Stadthalle\r\n\r\n" +
            "Nr.;Titel;Komponist*in;Bearbeiter*in;Dauer (Min.)\r\n" +
            '1;Abel Tasman;Kees Vlak;;7\r\n2;"Zugabe; laut";\'=Muster;;\r\n',
    );

    // Nothing is stored: reopening shows the gap again.
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("gema-dialog")).toBeHidden();
    await page.getByTestId("program-gema").click();
    await expect(page.getByTestId("gema-composer").nth(1)).toHaveValue("");
    expect(writes).toEqual([]);
});

test("opens a print view", async ({ page, api, context }) => {
    mocks(api, twoWorks);
    await context.addInitScript(() => { window.print = () => {}; });
    await openEvent(page);
    await page.getByTestId("program-gema").click();
    const [popup] = await Promise.all([page.waitForEvent("popup"), page.getByTestId("gema-print").click()]);
    await expect(popup.getByRole("heading", { name: "Werkliste" })).toBeVisible();
    await expect(popup.getByText("Stadthalle")).toBeVisible();
    await expect(popup.getByRole("cell", { name: "Kees Vlak" })).toBeVisible();
});

test("explains an empty program instead of exporting", async ({ page, api }) => {
    mocks(api, []);
    await openEvent(page);
    await page.getByTestId("program-gema").click();
    await expect(page.getByTestId("gema-empty")).toBeVisible();
    await expect(page.getByTestId("gema-csv")).toHaveCount(0);
    await expect(page.getByTestId("gema-print")).toHaveCount(0);
});

test("is hidden from plain members", async ({ page, api }) => {
    mocks(api, twoWorks, false);
    await openEvent(page);
    await expect(page.getByTestId("program-play")).toBeVisible();
    await expect(page.getByTestId("program-gema")).toHaveCount(0);
});

test("fits a phone screen", async ({ page, api }) => {
    await page.setViewportSize({ width: 375, height: 800 });
    mocks(api, twoWorks);
    await openEvent(page);
    await page.getByTestId("program-gema").click();
    await expect(page.getByTestId("gema-row")).toHaveCount(2);
    const overflow = await page.getByTestId("gema-dialog").evaluate((el) => el.scrollWidth - el.clientWidth);
    expect(overflow).toBe(0);
});
