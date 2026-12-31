import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";

const inDays = (days: number) => new Date(Date.now() + days * 86_400_000).toISOString();

const event = (id: string, summary: string, days: number, overrides = {}) => ({
    id, clubId: CLUB_ID, clubName: "E2E Musikverein", summary, description: "", location: "Vereinsheim",
    eventType: "REHEARSAL", startDate: inDays(days), endDate: "", cancelled: false, myStatus: "", myReason: "",
    yesCount: 3, noCount: 1, maybeCount: 0, undecidedCount: 2, ...overrides,
});

const bootstrap = (api: ApiMock) => {
    const events = [event("ev1", "Generalprobe", 2), event("ev2", "Neujahrskonzert", 5, { eventType: "CONCERT" })];
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, byClub: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, {
        role: "LEITER", can_manage_roles: true, can_invite_members: true, can_manage_events: true, section_write: {},
    });
    api.json("/v1/club-events", events);
    api.json(`/v1/clubs/${CLUB_ID}/events`, events, { method: "GET" });
    api.json("/availability", { expectedCount: 3, totalCount: 6 });
    api.json("/program", []);
    api.json("/rehearsal-hints", [
        { id: "h1", title: "Second Suite", barFrom: 41, barTo: 56, text: "leicht", forMe: true, practiced: false },
    ]);
};

test.use({ locale: "de-DE" });

test("start page answers the next event and shows the coming weeks", async ({ page, api }) => {
    bootstrap(api);
    await page.goto("/ui/dashboard");
    const next = page.getByTestId("next-event");
    await expect(page.getByRole("heading", { name: "Hallo Erika" })).toBeVisible();
    await expect(page.getByText("2 Termine warten noch auf deine Antwort.")).toBeVisible();
    await expect(next).toContainText("Generalprobe");
    await expect(next).toContainText("Takt 41–56");
    await expect(page.getByRole("group", { name: "Die nächsten vier Wochen" }).getByRole("link", { name: /Neujahrskonzert/ })).toBeVisible();

    const [sent] = await Promise.all([
        page.waitForRequest((r) => r.method() === "PUT" && r.url().endsWith("/events/ev1/response")),
        next.getByRole("button", { name: "Zusagen" }).click(),
    ]);
    expect(sent.postDataJSON()).toMatchObject({ status: "YES" });
});

test("start page search leads to the matching sheet music", async ({ page, api }) => {
    bootstrap(api);
    await page.goto("/ui/dashboard");
    await page.getByRole("searchbox", { name: "Noten suchen" }).fill("Marsch & Co");
    const [request] = await Promise.all([
        page.waitForRequest((r) => r.url().includes("/v1/elements/notes?") && r.url().includes("noteName=")),
        page.keyboard.press("Enter"),
    ]);
    expect(new URL(request.url()).searchParams.get("noteName")).toBe("Marsch & Co");
    await expect(page).toHaveURL(/noteManagement\/notes/);
});

test("club areas are grouped and events are created in a dialog", async ({ page, api }) => {
    bootstrap(api);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=statistik`);
    await expect(page.getByRole("link", { name: "Statistik" })).toHaveAttribute("aria-current", "page");
    await page.getByRole("navigation", { name: "Ansicht" }).getByRole("link", { name: "Termine" }).click();

    const concert = page.getByRole("button", { name: "Neujahrskonzert", exact: true });
    await expect(concert).toHaveAttribute("aria-expanded", "false");
    await concert.click();
    await expect(concert).toHaveAttribute("aria-expanded", "true");

    await page.getByRole("button", { name: "Termin anlegen" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Titel").fill("Gesamtprobe");
    await dialog.getByLabel("Beginn").fill("2030-01-10T19:30");
    const [created] = await Promise.all([
        page.waitForRequest((r) => r.method() === "POST" && r.url().endsWith(`/clubs/${CLUB_ID}/events`)),
        dialog.getByRole("button", { name: "Speichern" }).click(),
    ]);
    expect(created.postDataJSON()).toMatchObject({ summary: "Gesamtprobe", eventType: "REHEARSAL" });
    await expect(dialog).toBeHidden();

    await page.getByRole("button", { name: "Termin bearbeiten" }).first().click();
    await expect(dialog.getByLabel("Titel")).toHaveValue("Generalprobe");
    await dialog.getByLabel("Ort").fill("Pfarrsaal");
    const [updated] = await Promise.all([
        page.waitForRequest((r) => r.method() === "PUT" && r.url().endsWith(`/clubs/${CLUB_ID}/events/ev1`)),
        dialog.getByRole("button", { name: "Speichern" }).click(),
    ]);
    expect(updated.postDataJSON()).toMatchObject({ summary: "Generalprobe", location: "Pfarrsaal" });
    await expect(dialog).toBeHidden();
});

test("sheet music opens on the first folder with its pieces", async ({ page, api }) => {
    bootstrap(api);
    const folder = (id: string, name: string) => ({ id, name, type: "folder", creator: { username: "e" } });
    api.json("/v1/elements/parentDecks", [folder("f1", "Märsche"), folder("f2", "Konzertstücke")]);
    api.json("/v1/elements/f1/children", [{ id: "n1", name: "Alte Kameraden", type: "note", creator: { username: "e" } }]);
    api.json("/v1/elements/f2/children", [{ id: "n2", name: "Second Suite", type: "note", creator: { username: "e" } }]);
    await page.goto("/ui/noteManagement");
    await expect(page.getByText("Alte Kameraden")).toBeVisible();
    await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: "Konzertstücke" }).click();
    await expect(page.getByText("Second Suite")).toBeVisible();
    await expect(page.getByText("Alte Kameraden")).toBeHidden();
});

test("phones get a bottom bar and nothing scrolls sideways", async ({ page, api }) => {
    bootstrap(api);
    await page.setViewportSize({ width: 375, height: 780 });
    const title = "Florentiner Marsch, Ausgabe für großes Blasorchester";
    api.json("/v1/elements/parentDecks", [{ id: "f1", name: "Märsche", type: "folder", creator: { username: "e" } }]);
    api.json("/v1/elements/f1/children", [{ id: "n1", name: title, type: "note", creator: { username: "e" } }]);
    for (const path of ["/dashboard", `/clubs/${CLUB_ID}?section=termine`, "/noteManagement/folders", "/myDates", "/myMessages"]) {
        await page.goto(`/ui${path}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        await page.waitForLoadState("networkidle");
        // <main> clips, so the page width alone would not reveal it.
        const overflow = await page.evaluate(() =>
            Math.max(...[document.documentElement, ...document.querySelectorAll("main")].map((el) => el.scrollWidth - el.clientWidth)),
        );
        expect(overflow, path).toBeLessThanOrEqual(0);
    }
    await page.getByRole("button", { name: "Mehr" }).click();
    await page.getByRole("dialog").getByRole("link", { name: "Instrumente" }).click();
    await expect(page).toHaveURL(/\/ui\/help/);
    await expect(page.getByRole("dialog")).toBeHidden();
});
