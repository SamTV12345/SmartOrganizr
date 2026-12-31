import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";

const event = {
    id: "ev1",
    clubId: CLUB_ID,
    summary: "Frühjahrskonzert",
    eventType: "CONCERT",
    startDate: "2030-05-05T19:00:00Z",
    cancelled: false,
    yesCount: 3,
    noCount: 1,
    maybeCount: 0,
    undecidedCount: 2,
};

const counts = (yesCount: number, maybeCount: number, openCount: number, noCount: number) => ({
    yesCount, maybeCount, openCount, noCount,
});

const lineup = {
    eventId: "ev1",
    unassignedCount: 2,
    namesHidden: false,
    sections: [
        { sectionId: "s1", sectionName: "Flöten", minLineup: 2, ...counts(3, 0, 0, 0), status: "OK" },
        { sectionId: "s2", sectionName: "Horn", minLineup: 2, ...counts(0, 0, 2, 0), status: "UNSURE" },
        { sectionId: "s3", sectionName: "Schlagwerk", ...counts(0, 0, 0, 0) },
        { sectionId: "s4", sectionName: "Tuba", minLineup: 1, ...counts(0, 0, 0, 1), status: "MISSING" },
    ],
};

const names: Record<string, { userId: string; displayName: string; answer: string }[]> = {
    s1: [
        { userId: "u1", displayName: "Anna Flöte", answer: "YES" },
        { userId: "u2", displayName: "Ben Flöte", answer: "YES" },
        { userId: "u3", displayName: "Cem Flöte", answer: "YES" },
    ],
    s2: [
        { userId: "u4", displayName: "Dora Horn", answer: "OPEN" },
        { userId: "u5", displayName: "Emil Horn", answer: "OPEN" },
    ],
    s4: [{ userId: "u6", displayName: "Tim Tuba", answer: "ABSENT" }],
};

const bootstrap = (api: ApiMock, manager: boolean) => {
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, {
        role: manager ? "LEITER" : "MITGLIED",
        can_manage_roles: manager,
        can_invite_members: manager,
        can_manage_events: manager,
        section_write: {},
    });
    api.json(`/v1/clubs/${CLUB_ID}/members`, []);
    api.json(`/v1/clubs/${CLUB_ID}/invitations`, []);
    api.json(`/v1/clubs/${CLUB_ID}/sections`, [{ id: "s4", name: "Tuba", memberCount: 1 }]);
    api.json(`/v1/clubs/${CLUB_ID}/events`, [event], { method: "GET" });
    api.json(`/v1/clubs/${CLUB_ID}/events/ev1/availability`, { expectedCount: 5, totalCount: 6, rows: [] });
    api.json(`/v1/clubs/${CLUB_ID}/lineup`, [lineup]);
    api.json(`/v1/clubs/${CLUB_ID}/events/ev1/lineup`, {
        ...lineup,
        sections: lineup.sections.map((section) => ({ ...section, members: names[section.sectionId] })),
    });
};

test("manager sees the lineup warning and opens the details", async ({ page, api }) => {
    bootstrap(api, true);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);

    const check = page.getByTestId("lineup-check");
    await expect(check).toContainText(/Tuba: (fehlt|missing), Horn: (unsicher|unsure)/, { timeout: 15_000 });
    await expect(page.getByTestId("lineup-section")).toHaveCount(0);

    await check.getByRole("button", { name: /Besetzung anzeigen|Show lineup/ }).click();
    await expect(page.getByTestId("lineup-section")).toHaveCount(4);
    const tuba = page.getByTestId("lineup-section").filter({ hasText: "Tuba" });
    await expect(tuba).toContainText(/(Abwesend|Absent): Tim Tuba/);
    await expect(tuba).toContainText(/1\s(abgesagt|declined)/);
    await expect(check).toContainText(/2 (Mitglieder|members)/);
});

test("plain member gets no lineup check and never requests it", async ({ page, api }) => {
    bootstrap(api, false);
    const requests: string[] = [];
    page.on("request", (request) => {
        if (request.url().includes("/lineup")) requests.push(request.url());
    });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);
    await expect(page.getByText("Frühjahrskonzert")).toBeVisible({ timeout: 15_000 });
    // The badge comes from a later request than the event, so the page has settled.
    await expect(page.getByText(/(?:erwartet|expected):\s*5\/6/i)).toBeVisible();
    await expect(page.getByTestId("lineup-check")).toHaveCount(0);
    expect(requests).toEqual([]);
});

test("manager sets and clears the minimum lineup of a section", async ({ page, api }) => {
    bootstrap(api, true);
    api.empty(`/v1/clubs/${CLUB_ID}/sections/s4/min-lineup`, { method: "PUT" });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=mitglieder`);

    const input = page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/);
    await expect(input).toHaveValue("", { timeout: 15_000 });

    await input.fill("0");
    await expect(page.getByText(/1 bis 999|1 to 999/)).toBeVisible();

    api.json(`/v1/clubs/${CLUB_ID}/sections`, [{ id: "s4", name: "Tuba", memberCount: 1, minLineup: 2 }], { method: "GET" });
    await input.fill("2");
    const [saved] = await Promise.all([
        page.waitForRequest((r) => r.method() === "PUT" && r.url().endsWith("/sections/s4/min-lineup")),
        input.press("Enter"),
    ]);
    expect(saved.postDataJSON()).toEqual({ minLineup: 2 });
    await expect(input).toHaveValue("2");
    await expect(input).toBeEnabled();

    await input.fill("");
    const [cleared] = await Promise.all([
        page.waitForRequest((r) => r.method() === "PUT" && r.url().endsWith("/sections/s4/min-lineup")),
        input.press("Enter"),
    ]);
    expect(cleared.postDataJSON()).toEqual({});
});

test("a change made while the previous one is still being saved is not lost", async ({ page, api }) => {
    bootstrap(api, true);
    const bodies: unknown[] = [];
    let running = 0;
    let overlapped = false;
    await page.route(`**/clubs/${CLUB_ID}/sections/s4/min-lineup`, async (route) => {
        overlapped ||= ++running > 1;
        bodies.push(route.request().postDataJSON());
        await new Promise((resolve) => setTimeout(resolve, 1000));
        running--;
        await route.fulfill({ status: 204 });
    });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=mitglieder`);

    const input = page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/);
    await input.fill("2");
    await input.press("Enter");
    await expect.poll(() => bodies.length).toBe(1);

    await input.fill("", { timeout: 500 });
    await input.press("Enter");
    await expect.poll(() => bodies).toEqual([{ minLineup: 2 }, {}]);
    // One after the other, so the older value cannot win on the server.
    expect(overlapped).toBe(false);
});

test("typing is not interrupted when the saved list arrives", async ({ page, api }) => {
    bootstrap(api, true);
    api.empty(`/v1/clubs/${CLUB_ID}/sections/s4/min-lineup`, { method: "PUT" });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=mitglieder`);
    const input = page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/);
    await expect(input).toBeVisible();

    const reloaded = Promise.withResolvers<void>();
    await page.route(`**/clubs/${CLUB_ID}/sections`, async (route) => {
        await reloaded.promise;
        await route.fulfill({ json: [{ id: "s4", name: "Tuba reloaded", memberCount: 1, minLineup: 2 }] });
    });
    await input.fill("2");
    await input.press("Enter");
    await page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/).fill("35");
    reloaded.resolve();
    await expect(page.getByText("Tuba reloaded")).toBeVisible();
    const after = page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/);
    await expect(after).toHaveValue("35");
    await expect(after).toBeFocused();
});

test("a minimum lineup that could not be saved can be sent again", async ({ page, api }) => {
    bootstrap(api, true);
    let attempts = 0;
    await page.route(`**/clubs/${CLUB_ID}/sections/s4/min-lineup`, (route) =>
        route.fulfill({ status: ++attempts === 1 ? 500 : 204 }),
    );
    await page.goto(`/ui/clubs/${CLUB_ID}?section=mitglieder`);

    const input = page.getByLabel(/(Mindestbesetzung|Minimum lineup) Tuba/);
    await input.fill("2");
    await input.press("Enter");
    await expect(input).toHaveAttribute("aria-invalid", "true");
    await input.press("Enter");
    await expect.poll(() => attempts).toBe(2);
    await expect(input).toHaveAttribute("aria-invalid", "false");
});
