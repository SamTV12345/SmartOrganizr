import type { Page } from "@playwright/test";
import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";

// Rehearsal preparation: the leadership maintains practice hints on an event,
// members see their own ones first, tick them off and open the sheet music.

const EVENT_ID = "event-prep-1";
const HINTS = `/v1/clubs/${CLUB_ID}/events/${EVENT_ID}/rehearsal-hints`;
const event = {
    id: EVENT_ID, clubId: CLUB_ID, clubName: "E2E Musikverein", summary: "Gesamtprobe", description: "", location: "Probelokal",
    eventType: "REHEARSAL", startDate: "2099-08-01T18:00:00Z", endDate: "", cancelled: false,
    myStatus: "YES", myReason: "", yesCount: 1, noCount: 0, maybeCount: 0, undecidedCount: 0,
};
type Hint = {
    id: string; title: string; text: string; position: number; forMe: boolean; practiced: boolean;
    scoreId?: string; sectionId?: string; sectionName?: string; barFrom?: number; barTo?: number; playStart?: number; partId?: string;
};
const hint = (h: Partial<Hint> & { id: string; title: string }): Hint => ({ text: "", position: 0, forMe: true, practiced: false, ...h });

/** Stateful backend for the hints; returns the bodies of the writes. */
async function hintBackend(page: Page, hints: Hint[]) {
    const writes: { method: string; path: string; body: unknown }[] = [];
    await page.route(`**/api${HINTS}**`, async (route) => {
        const req = route.request();
        const path = new URL(req.url()).pathname.split("/rehearsal-hints")[1];
        const body = req.method() === "GET" || req.method() === "DELETE" ? undefined : req.postDataJSON();
        if (req.method() !== "GET") writes.push({ method: req.method(), path, body });
        const id = path.split("/")[1];
        if (req.method() === "POST") hints.push(hint({ id: `h${hints.length + 1}`, ...body }));
        else if (path === "/order") hints.sort((a, b) => body.ids.indexOf(a.id) - body.ids.indexOf(b.id));
        else if (req.method() === "DELETE") hints.splice(hints.findIndex((h) => h.id === id), 1);
        else if (req.method() === "PUT") Object.assign(hints.find((h) => h.id === id)!, body);
        if (req.method() === "DELETE" || path.endsWith("/practiced")) return route.fulfill({ status: 204 });
        return route.fulfill({ json: hints });
    });
    return writes;
}

function clubMocks(api: ApiMock) {
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, {
        role: "LEITER", can_manage_roles: true, can_invite_members: true, can_manage_events: true, section_write: {},
    });
    api.json(`/v1/clubs/${CLUB_ID}/sections`, [{ id: "sec-kl", name: "Klarinetten", memberCount: 3 }]);
    api.json(`/v1/clubs/${CLUB_ID}/events`, [event]);
    api.json(`/events/${EVENT_ID}/availability`, { expectedCount: 1, totalCount: 1 });
    api.json(`/events/${EVENT_ID}/program`, [{ id: "p1", title: "Abel Tasman", position: 0, scoreId: "s1" }, { id: "p2", title: "Zugabe", position: 1 }]);
    api.json(`/v1/clubs/${CLUB_ID}/scores`, [{ id: "s1", title: "Abel Tasman", partCount: 1 }, { id: "s2", title: "Florentiner Marsch", partCount: 1 }]);
}

test.use({ locale: "de-DE" });

test("leadership adds, edits, sorts and deletes hints", async ({ page, api }) => {
    clubMocks(api);
    const writes = await hintBackend(page, []);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);
    await page.getByTestId("rehearsal-prep-toggle").click();
    await expect(page.getByText("Noch keine Hinweise zum Üben.")).toBeVisible();

    // From the program, for one section, with bars.
    await page.getByTestId("rehearsal-hint-add").click();
    const form = page.getByTestId("rehearsal-hint-form");
    const save = form.getByRole("button", { name: "Speichern" });
    await expect(save).toBeDisabled();
    await form.getByLabel("Stück").selectOption({ label: "Abel Tasman" });
    await form.getByLabel("Register").selectOption({ label: "Klarinetten" });
    await form.getByLabel("Takt von").fill("64");
    await form.getByLabel("Takt bis").fill("40");
    await expect(form.getByText("Prüfe die Takte", { exact: false })).toBeVisible();
    await expect(save).toBeDisabled();
    await form.getByLabel("Takt von").fill("40");
    await form.getByLabel("Takt bis").fill("64");
    await form.getByLabel("Hinweis", { exact: true }).fill("Übergang langsam üben");
    await save.click();
    const items = page.getByTestId("rehearsal-hint");
    await expect(items).toHaveCount(1);
    await expect(items.first()).toContainText("Takt 40–64");
    expect(writes[0].body).toEqual({ title: "Abel Tasman", scoreId: "s1", sectionId: "sec-kl", barFrom: 40, barTo: 64, text: "Übergang langsam üben" });

    // Free title.
    await page.getByTestId("rehearsal-hint-add").click();
    await form.getByLabel("Titel eingeben").fill("Tonleitern");
    await save.click();
    await expect(items).toHaveCount(2);

    await items.nth(1).getByRole("button", { name: "Nach oben" }).click();
    await expect(items.first()).toContainText("Tonleitern");
    expect(writes.at(-1)).toMatchObject({ path: "/order", body: { ids: ["h2", "h1"] } });

    // Editing keeps the link to the score.
    await items.nth(1).getByRole("button", { name: "Hinweis bearbeiten" }).click();
    await expect(form.getByLabel("Stück")).toHaveValue("score:s1");
    await form.getByLabel("Takt bis").fill("");
    await save.click();
    await expect(items.nth(1)).toContainText("Takt 40");
    expect(writes.at(-1)).toMatchObject({ method: "PUT", path: "/h1", body: { scoreId: "s1", barFrom: 40 } });

    await items.first().getByRole("button", { name: "Hinweis löschen" }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Hinweis löschen" }).click();
    await expect(items).toHaveCount(1);
});

test("member sees own hints, ticks them and opens the right piece", async ({ page, api }) => {
    api.json(`/v1/clubs/${E2E_USER.sub}`, []);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json("/v1/club-events", [event]);
    api.json(`/v1/clubs/${CLUB_ID}/events/${EVENT_ID}`, event);
    api.json(`/events/${EVENT_ID}/program/playlist`, [
        { entryId: "e1", title: "Ansage", position: 0, match: "none", pdfAvailable: false },
        { entryId: "e2", title: "Abel Tasman", position: 1, match: "choosePart", pdfAvailable: false, scoreId: "s1", parts: [{ id: "tuba", name: "Tuba", ownSection: false }] },
    ]);
    const writes = await hintBackend(page, [
        hint({ id: "h1", title: "Abel Tasman", scoreId: "s1", sectionId: "sec-kl", sectionName: "Klarinetten", barFrom: 40, barTo: 64, text: "Übergang langsam üben", playStart: 2 }),
        hint({ id: "h2", title: "Florentiner Marsch", scoreId: "s2", partId: "part-2", text: "Trio auswendig" }),
        hint({ id: "h3", title: "Tonleitern" }),
        hint({ id: "h4", title: "Zugabe", sectionId: "sec-tb", sectionName: "Tuben", forMe: false }),
    ]);
    await page.goto("/ui/myDates");
    await page.getByRole("button", { name: "Vereinstermine" }).click();
    await page.getByTestId("rehearsal-prep-toggle").click();

    const items = page.getByTestId("rehearsal-hint");
    await expect(items).toHaveCount(3);
    await expect(page.getByTestId("rehearsal-hint-add")).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Hinweis bearbeiten" })).toHaveCount(0);
    await page.getByRole("button", { name: "Alle Register" }).click();
    await expect(items).toHaveCount(4);

    await items.first().getByRole("checkbox").click();
    await expect(items.first().getByRole("checkbox")).toBeChecked();
    expect(writes).toEqual([{ method: "PUT", path: "/h1/practiced", body: { practiced: true } }]);

    // No sheet music, no button.
    await expect(items.nth(2).getByRole("button", { name: "Noten öffnen" })).toHaveCount(0);

    // Not in the program: the own part from the archive in a new tab.
    const partRequest = page.waitForRequest(`**/api/v1/clubs/${CLUB_ID}/scores/s2/parts/part-2/pdf`);
    const popup = page.waitForEvent("popup");
    await items.nth(1).getByRole("button", { name: "Noten öffnen" }).click();
    await partRequest;
    await (await popup).close();

    // In the program: play mode starts at that piece.
    await items.first().getByRole("button", { name: "Noten öffnen" }).click();
    await expect(page).toHaveURL(new RegExp(`/play/event/${CLUB_ID}/${EVENT_ID}\\?start=2$`));
    await expect(page.getByTestId("player-status")).toContainText("Abel Tasman – Stück 2/2");
});
