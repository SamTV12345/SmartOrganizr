import { test, expect, baseClub, CLUB_ID, E2E_USER } from "./fixtures";

// Asking external musicians for an event: the leadership's overview with a
// one-time link, and the public page behind it (no login).

const EVENT_ID = "event-sub-1";
const TOKEN = "a".repeat(64);
const BASE = `/v1/clubs/${CLUB_ID}/events/${EVENT_ID}/substitutes`;

test.use({ locale: "de-DE" });

const event = (overrides: Record<string, unknown> = {}) => ({
    id: EVENT_ID, clubId: CLUB_ID, summary: "Frühjahrskonzert", description: "", location: "Stadthalle", eventType: "CONCERT",
    startDate: "2099-05-01T18:00:00Z", endDate: "", cancelled: false, myStatus: "", myReason: "",
    yesCount: 0, noCount: 0, maybeCount: 0, undecidedCount: 0, ...overrides,
});

function clubMocks(api: import("./fixtures").ApiMock, manager = true) {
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
    api.json(`/v1/clubs/${CLUB_ID}/sections`, []);
    api.json(`/v1/clubs/${CLUB_ID}/events`, [event()]);
    api.json(`/events/${EVENT_ID}/availability`, { expectedCount: 0, totalCount: 0 });
    api.json(`/v1/clubs/${CLUB_ID}/scores`, [{ id: "score-1", title: "Abel Tasman", partCount: 2 }]);
    api.json(`/v1/clubs/${CLUB_ID}/scores/score-1`, {
        id: "score-1", title: "Abel Tasman", partCount: 2,
        parts: [{ id: "part-1", name: "1. Horn" }, { id: "part-2", name: "2. Horn" }],
    });
}

test("leader creates a request, gets the link and mails it only on click", async ({ page, api }) => {
    clubMocks(api);
    let created: Record<string, unknown> | null = null;
    const mails: unknown[] = [];
    await page.route(`**/api${BASE}`, (route) => {
        if (route.request().method() === "POST") {
            created = route.request().postDataJSON();
            return route.fulfill({ json: { requestId: "r1", token: TOKEN, url: `https://club.example/ui/substitute/${TOKEN}` } });
        }
        return route.fulfill({
            json: created
                ? [{ id: "r1", name: "Eva Extern", instrument: "Horn", email: "eva@example.org", message: null, status: "OPEN", comment: null, respondedAt: null, createdAt: "2027-01-01T10:00:00Z", parts: [{ id: "part-1", name: "1. Horn", scoreTitle: "Abel Tasman" }] }]
                : [],
        });
    });
    await page.route(`**/api${BASE}/r1/mail`, (route) => {
        mails.push(route.request().postDataJSON());
        return route.fulfill({ status: 204 });
    });

    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);
    await page.getByTestId("substitutes-toggle").click();
    await expect(page.getByText("Noch keine Aushilfe angefragt.")).toBeVisible();
    await page.getByRole("button", { name: "Aushilfe anfragen" }).click();
    const panel = page.getByTestId("substitutes-panel");
    await panel.getByLabel("Name").fill("Eva Extern");
    await panel.getByLabel("Register / Instrument").fill("Horn");
    await panel.getByLabel("E-Mail (optional)").fill("eva@example.org");
    await panel.getByLabel("Stimmen freigeben (optional)").selectOption("score-1");
    await panel.getByRole("checkbox", { name: "1. Horn" }).click();
    await expect(page.getByTestId("substitute-picked")).toContainText("Abel Tasman · 1. Horn");
    await panel.getByRole("button", { name: "Link erstellen" }).click();

    await expect(page.getByLabel("Link für die Aushilfe")).toHaveValue(`https://club.example/ui/substitute/${TOKEN}`);
    expect(created).toEqual({ name: "Eva Extern", instrument: "Horn", email: "eva@example.org", message: "", partIds: ["part-1"] });
    expect(mails).toEqual([]);

    await page.getByRole("button", { name: "Per E-Mail senden" }).click();
    await expect(page.getByText("E-Mail an eva@example.org verschickt.")).toBeVisible();
    expect(mails).toEqual([{ token: TOKEN }]);
});

test("leader sees answers, renews, revokes and deletes", async ({ page, api }) => {
    clubMocks(api);
    const calls: string[] = [];
    await page.route(`**/api${BASE}**`, (route) =>
        route.fulfill({
            json: [
                { id: "r1", name: "Eva Extern", instrument: "Horn", email: null, message: null, status: "YES", comment: "Komme gern", respondedAt: "2027-01-02T10:00:00Z", createdAt: "2027-01-01T10:00:00Z", parts: [] },
                { id: "r2", name: "Max Alt", instrument: "Tuba", email: null, message: null, status: "REVOKED", comment: null, respondedAt: null, createdAt: "2027-01-01T11:00:00Z", parts: [] },
            ],
        }),
    );
    await page.route(`**/api${BASE}/*/**`, (route) => {
        calls.push(`${route.request().method()} ${new URL(route.request().url()).pathname.split("/substitutes/")[1]}`);
        return route.request().url().endsWith("/link")
            ? route.fulfill({ json: { requestId: "r1", token: TOKEN, url: `https://club.example/ui/substitute/${TOKEN}` } })
            : route.fulfill({ status: 204 });
    });
    await page.route(`**/api${BASE}/r2`, (route) => {
        calls.push(`${route.request().method()} r2`);
        return route.fulfill({ status: 204 });
    });

    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);
    await page.getByTestId("substitutes-toggle").click();
    const [first, second] = [page.getByTestId("substitute-row").nth(0), page.getByTestId("substitute-row").nth(1)];
    await expect(first).toContainText("Zugesagt");
    await expect(first).toContainText("Komme gern");
    await expect(second).toContainText("Zurückgezogen");
    await expect(second.getByRole("button", { name: "Neuer Link" })).toHaveCount(0);

    const confirm = async (row: typeof first, name: string) => {
        await row.getByRole("button", { name }).click();
        await page.getByRole("alertdialog").getByRole("button", { name }).click();
        await expect(page.getByRole("alertdialog")).toHaveCount(0);
    };
    await confirm(first, "Neuer Link");
    await expect(page.getByTestId("substitute-link")).toBeVisible();
    // Without an address there is nothing to mail.
    await expect(page.getByRole("button", { name: "Per E-Mail senden" })).toHaveCount(0);
    await confirm(first, "Zurückziehen");
    await confirm(second, "Löschen");
    await expect.poll(() => calls).toEqual(["POST r1/link", "POST r1/revoke", "DELETE r2"]);
});

test("members without the role do not see substitutes", async ({ page, api }) => {
    clubMocks(api, false);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=termine`);
    await expect(page.getByText("Frühjahrskonzert").first()).toBeVisible();
    await expect(page.getByTestId("substitutes-toggle")).toHaveCount(0);
});

const publicView = (overrides: Record<string, unknown> = {}) => ({
    clubName: "E2E Musikverein", summary: "Frühjahrskonzert", startDate: "2099-05-01T18:00:00Z", endDate: "2099-05-01T21:00:00Z",
    location: "Stadthalle", instrument: "1. Horn", message: "Magst du aushelfen?", cancelled: false, canAnswer: true,
    status: "OPEN", comment: null, partCount: 1, parts: [], ...overrides,
});

test("substitute accepts without login and then gets the parts", async ({ page, api }) => {
    const requests: string[] = [];
    page.on("request", (r) => requests.push(r.url()));
    api.json(`/public/substitutes/${TOKEN}`, publicView());
    let answer: unknown = null;
    await page.route(`**/api/public/substitutes/${TOKEN}/response`, (route) => {
        answer = route.request().postDataJSON();
        return route.fulfill({
            json: publicView({ status: "YES", comment: "Gern", parts: [{ id: "part-1", name: "1. Horn", scoreTitle: "Abel Tasman" }] }),
        });
    });

    await page.goto(`/ui/substitute/${TOKEN}`);
    await expect(page.getByText("E2E Musikverein sucht eine Aushilfe")).toBeVisible();
    await expect(page.getByText("Magst du aushelfen?")).toBeVisible();
    await expect(page.getByText("Nach deiner Zusage kannst du hier 1 Stimme herunterladen.")).toBeVisible();
    await expect(page.getByRole("link")).toHaveCount(0);

    await page.getByLabel("Kommentar (optional)").fill("Gern");
    await page.getByRole("button", { name: "Zusagen" }).click();
    await expect(page.getByTestId("substitute-status")).toHaveText("Du hast zugesagt. Danke!");
    expect(answer).toEqual({ status: "YES", comment: "Gern" });
    await expect(page.getByRole("link", { name: "Abel Tasman · 1. Horn" })).toHaveAttribute(
        "href",
        new RegExp(`/api/public/substitutes/${TOKEN}/parts/part-1/pdf$`),
    );
    // The token must not reach the identity provider, nor any other endpoint.
    expect(requests.filter((u) => u.includes("kc.e2e.local") || new URL(u).pathname === "/public")).toEqual([]);
    expect(requests.filter((u) => u.includes("/api/") && !u.includes("/api/public/substitutes/"))).toEqual([]);
});

test("cancelled events take no answers and dead links say so", async ({ page, api }) => {
    api.json(`/public/substitutes/${TOKEN}`, publicView({ cancelled: true, canAnswer: false }));
    await page.goto(`/ui/substitute/${TOKEN}`);
    await expect(page.getByText("Der Termin wurde abgesagt.")).toBeVisible();
    await expect(page.getByRole("button", { name: "Zusagen" })).toHaveCount(0);

    await page.route("**/api/public/substitutes/dead", (route) =>
        route.fulfill({ status: 404, contentType: "text/plain; charset=utf-8", body: "not found" }),
    );
    await page.goto("/ui/substitute/dead");
    await expect(page.getByText("Dieser Link ist nicht gültig")).toBeVisible();
});
