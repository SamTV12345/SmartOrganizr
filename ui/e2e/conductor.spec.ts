import { test, expect, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";
import type { Page } from "@playwright/test";

// Somebody leads through the program of an event, the others open the same piece.

const EVENT_ID = "event-conduct-1";
const PLAY = `/ui/play/event/${CLUB_ID}/${EVENT_ID}`;
type State = { active: boolean; mine: boolean; mayConduct: boolean; name?: string; entryId?: string };

const mockEvent = async (page: Page, api: ApiMock, state: State) => {
    api.json(`/v1/clubs/${E2E_USER.sub}`, []);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/events/${EVENT_ID}`, { id: EVENT_ID, summary: "Festkonzert" });
    api.json(`/v1/clubs/${CLUB_ID}/events/${EVENT_ID}/program/playlist`, ["Ouvertüre", "Marsch", "Polka"].map((title, position) => ({ entryId: `e${position + 1}`, title, position, match: "none", pdfAvailable: false })));
    const server = { state, led: [] as string[], stopped: 0, failing: 0 };
    await page.route(`**/api/v1/clubs/${CLUB_ID}/events/${EVENT_ID}/conduct`, (route) => {
        const method = route.request().method();
        if (method === "GET") return route.fulfill({ json: server.state });
        if (method === "DELETE") {
            server.stopped++;
            server.state = { active: false, mine: false, mayConduct: true };
            return route.fulfill({ status: 204 });
        }
        if (server.failing-- > 0) return route.abort();
        const { entryId } = route.request().postDataJSON();
        server.led.push(entryId);
        server.state = { active: true, mine: true, mayConduct: true, name: "Erika", entryId };
        return route.fulfill({ status: 204 });
    });
    return server;
};

const status = (page: Page) => page.getByTestId("player-status");
/** The toolbar shows briefly at the start and hides by itself; after that Escape brings it back. */
const openMenu = async (page: Page) => {
    const close = page.getByRole("button", { name: "Schließen" }).first();
    await expect(status(page)).not.toBeEmpty();
    await expect(close).toBeHidden();
    await page.keyboard.press("Escape");
    await expect(close).toBeVisible();
};
/** The stream of the stand-in ends at once and is opened again after 5 seconds, like after a lost connection. */
const RECONNECT = { timeout: 12_000 };

test.use({ locale: "de-DE" });

test("a member follows the conductor, looks something up and stops following", async ({ page, api }) => {
    const server = await mockEvent(page, api, { active: true, mine: false, mayConduct: false, name: "Maria Muster", entryId: "e2" });
    await page.goto(PLAY);
    // Whoever comes later starts with the current piece.
    await expect(status(page)).toHaveText(/^Marsch/);
    await expect(page.getByRole("button", { name: "Du folgst Maria Muster" })).toBeVisible();

    // Turning pages oneself is possible until the next piece comes.
    await page.keyboard.press("PageUp");
    await expect(status(page)).toHaveText(/^Ouvertüre/);
    server.state = { ...server.state, entryId: "e3" };
    await expect(status(page)).toHaveText(/^Polka/, RECONNECT);

    await page.getByRole("button", { name: "Du folgst Maria Muster" }).click();
    server.state = { ...server.state, entryId: "e1" };
    await page.waitForResponse((r) => r.url().endsWith("/conduct"), RECONNECT);
    await expect(status(page)).toHaveText(/^Polka/);
    await page.getByRole("button", { name: "Maria Muster folgen" }).click();
    await expect(status(page)).toHaveText(/^Ouvertüre/);

    await openMenu(page);
    await expect(page.getByRole("button", { name: /Dirigieren/ })).toHaveCount(0);
    server.state = { active: false, mine: false, mayConduct: false };
    await expect(page.getByRole("button", { name: "Du folgst Maria Muster" })).toBeHidden(RECONNECT);
    await expect(status(page)).toHaveText(/^Ouvertüre/);
});

test("the conductor's pieces are sent, also after a failure, until the player is closed", async ({ page, api }) => {
    const server = await mockEvent(page, api, { active: false, mine: false, mayConduct: true });
    // Opened from within the app, so that closing leads back there.
    await page.goto("/ui/myDates");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.evaluate((path) => {
        history.pushState(null, "", path);
        dispatchEvent(new PopStateEvent("popstate"));
    }, PLAY);
    await openMenu(page);
    await page.getByRole("button", { name: "Dirigieren: Alle öffnen dasselbe Stück" }).click();
    await expect(page.getByText("Du dirigierst")).toBeVisible();
    await expect.poll(() => server.led).toEqual(["e1"]);
    await page.keyboard.press("PageDown");
    await expect.poll(() => server.led).toEqual(["e1", "e2"]);

    server.failing = 1;
    await page.keyboard.press("PageDown");
    await expect.poll(() => server.led, { timeout: 10_000 }).toEqual(["e1", "e2", "e3"]);

    // A reload does not take the conductor away.
    await page.reload();
    await expect(page.getByText("Du dirigierst")).toBeVisible();
    expect(server.stopped).toBe(0);
    await openMenu(page);
    await page.getByRole("button", { name: "Schließen" }).first().click();
    await expect.poll(() => server.stopped).toBe(1);
});

test("the conductor becomes a follower when somebody takes over, and can take over again", async ({ page, api }) => {
    const server = await mockEvent(page, api, { active: false, mine: false, mayConduct: true });
    await page.goto(PLAY);
    await openMenu(page);
    await page.getByRole("button", { name: "Dirigieren: Alle öffnen dasselbe Stück" }).click();
    await expect.poll(() => server.led).toEqual(["e1"]);
    server.state = { active: true, mine: false, mayConduct: true, name: "Maria Muster", entryId: "e3" };
    await expect(page.getByRole("button", { name: "Du folgst Maria Muster" })).toBeVisible(RECONNECT);
    await expect(status(page)).toHaveText(/^Polka/);
    expect(server.stopped).toBe(0);

    await page.getByRole("button", { name: "Dirigieren übernehmen von Maria Muster" }).click();
    await expect(page.getByText("Du dirigierst")).toBeVisible();
    await expect.poll(() => server.led).toEqual(["e1", "e3"]);
    await expect(page.getByText("Du dirigierst")).toBeVisible();
    await page.getByRole("button", { name: "Dirigieren beenden" }).click();
    await expect(page.getByText("Du dirigierst")).toBeHidden();
    await expect.poll(() => server.stopped).toBe(1);
});

test("whoever has another page open is invited to join", async ({ page, api }) => {
    await mockEvent(page, api, { active: true, mine: false, mayConduct: false, name: "Maria Muster", entryId: "e2" });
    await page.route("**/v1/notifications/stream", (route) =>
        route.fulfill({
            contentType: "text/event-stream",
            body: `data: ${JSON.stringify({ type: "club_event_conducted", clubId: CLUB_ID, eventId: EVENT_ID, preview: "Festkonzert" })}\n\n`,
        }),
    );
    await page.goto("/ui/myDates");
    const toast = page.getByTestId("reminder-toast");
    await expect(toast).toContainText("„Festkonzert“ wird gerade dirigiert.");
    await toast.getByRole("link", { name: "Mitspielen" }).click();
    await expect(status(page)).toHaveText(/^Marsch/);
});
