import { test, expect, type ApiMock, E2E_USER } from "./fixtures";
import type { Page } from "@playwright/test";

// Push notifications: switching them on in the profile, and what the service worker makes
// of a message. The push service of the browser maker is replaced.

const ORIGIN = "https://localhost:5173";
const KEY = "BNcRdreALRFXTkOOUHK1EtK2wtaz5Ry4YfYCA_0QTpQtUbVlUls0VJXg7A8u-Ts1XbjhazAkj7I99e8QcYP7DkM";

/** The browser's part: a subscription that lives as long as the page's storage. */
const fakePushManager = (page: Page) =>
    page.addInitScript(() => {
        const KEY = "fake-push";
        const make = (endpoint: string) => ({
            endpoint,
            options: {},
            toJSON: () => ({ endpoint, keys: { p256dh: "p", auth: "a" } }),
            unsubscribe: async () => { localStorage.removeItem(KEY); return true; },
        });
        const own = { getSubscription: async () => { const e = localStorage.getItem(KEY); return e ? make(e) : null; },
            subscribe: async () => { localStorage.setItem(KEY, "https://push.example/1"); return make("https://push.example/1"); } };
        // A real service worker would load the page past the mocked API.
        const registration = { pushManager: own } as unknown as ServiceWorkerRegistration;
        navigator.serviceWorker.getRegistration = async () => registration;
        Object.defineProperty(navigator.serviceWorker, "ready", { value: Promise.resolve(registration) });
    });

const mockServer = async (page: Page, api: ApiMock) => {
    const calls: string[] = [];
    api.json("/v1/push/key", { publicKey: KEY });
    await page.route("**/api/v1/push/subscriptions**", (route) => {
        const request = route.request();
        const body = request.method() === "PUT" ? request.postDataJSON() : undefined;
        calls.push(body ? `PUT ${body.endpoint} ${body.language} events:${body.events} messages:${body.messages}` : `${request.method()} ${request.url().split("/").pop()}`);
        return body ? route.fulfill({ json: { id: "device-1" } }) : route.fulfill({ status: 204 });
    });
    return calls;
};

/** The dev server does not register the service worker by itself. */
const startWorker = async (page: Page) => {
    await expect(page.getByText("Benachrichtigungen auf diesem Gerät")).toBeVisible();
    await page.evaluate(async () => {
        await navigator.serviceWorker.register("/ui/sw.js", { scope: "/ui/" });
        await navigator.serviceWorker.ready;
    });
};

// The slim browser Playwright uses otherwise refuses all notifications.
test.use({ locale: "de-DE", channel: "chromium" });

test("switching notifications on, choosing and off again", async ({ page, api, context }) => {
    await context.grantPermissions(["notifications"], { origin: ORIGIN });
    await fakePushManager(page);
    const calls = await mockServer(page, api);
    await page.goto("/ui/profile/edit");

    await page.getByRole("button", { name: "Benachrichtigungen einschalten" }).click();
    const messages = page.getByRole("checkbox", { name: "Neue Nachrichten" });
    await expect(messages).toBeChecked();
    await expect(page.getByRole("checkbox", { name: /^Termine/ })).toBeChecked();
    await messages.click();
    await expect(messages).not.toBeChecked();
    const on = "PUT https://push.example/1 de events:true";
    expect(calls).toEqual([`${on} messages:true`, `${on} messages:false`]);

    // At the next start the server gets the subscription again, in case it was replaced.
    calls.length = 0;
    await page.reload();
    await expect.poll(() => calls).toContain(`${on} messages:false`);
    await expect(messages).not.toBeChecked();

    calls.length = 0;
    await page.getByRole("button", { name: "Ausschalten" }).click();
    await expect(page.getByRole("button", { name: "Benachrichtigungen einschalten" })).toBeVisible();
    expect(calls).toEqual(["DELETE device-1"]);
    expect(await page.evaluate(() => localStorage.getItem("fake-push"))).toBeNull();
});

test("signing out ends the notifications for this device", async ({ page, api, context }) => {
    await context.grantPermissions(["notifications"], { origin: ORIGIN });
    await fakePushManager(page);
    const calls = await mockServer(page, api);
    await page.goto("/ui/profile/edit");
    await page.getByRole("button", { name: "Benachrichtigungen einschalten" }).click();
    await expect(page.getByRole("button", { name: "Ausschalten" })).toBeVisible();
    await page.getByRole("button", { name: new RegExp(E2E_USER.name ?? "Erika") }).click();
    await page.getByRole("menuitem", { name: "Abmelden" }).click();
    await expect.poll(() => calls.at(-1)).toBe("DELETE device-1");
});

test("somebody else on the same device does not get them", async ({ page, api, context }) => {
    await context.grantPermissions(["notifications"], { origin: ORIGIN });
    await fakePushManager(page);
    await mockServer(page, api);
    await page.goto("/ui/profile/edit");
    await expect(page.getByRole("button", { name: "Benachrichtigungen einschalten" })).toBeVisible();
    await page.evaluate(() => localStorage.setItem("fake-push", "https://push.example/other"));
    await page.reload();
    await expect(page.getByRole("button", { name: "Benachrichtigungen einschalten" })).toBeVisible();
    await expect.poll(() => page.evaluate(() => localStorage.getItem("fake-push"))).toBeNull();
});

test("a blocked browser is explained", async ({ page, api }) => {
    await page.addInitScript(() => { Notification.requestPermission = async () => "denied"; });
    await mockServer(page, api);
    await page.goto("/ui/profile/edit");
    await page.getByRole("button", { name: "Benachrichtigungen einschalten" }).click();
    await expect(page.getByRole("alert").filter({ hasText: "Browser" })).toContainText("Dein Browser blockiert Benachrichtigungen");
});

test.describe("on an iPhone", () => {
    test.use({ userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1", viewport: { width: 390, height: 844 } });
    test("it says that the app has to be on the home screen", async ({ page, api: _api }) => {
        await page.goto("/ui/profile/edit");
        await expect(page.getByText("„Zum Home-Bildschirm“ wählen")).toBeVisible();
        await expect(page.getByRole("button", { name: "Benachrichtigungen einschalten" })).toHaveCount(0);
    });
});

test("the service worker shows a message and replaces the one before", async ({ page, api: _api, context }) => {
    await context.grantPermissions(["notifications"], { origin: ORIGIN });
    await page.goto("/ui/profile/edit");
    const cdp = await context.newCDPSession(page);
    const registered = new Promise<string>((resolve) =>
        cdp.on("ServiceWorker.workerRegistrationUpdated", ({ registrations }) => registrations[0] && resolve(registrations[0].registrationId)),
    );
    await cdp.send("ServiceWorker.enable");
    await startWorker(page);
    const registrationId = await registered;
    const deliver = (data: object) => cdp.send("ServiceWorker.deliverPushMessage", { origin: ORIGIN, registrationId, data: JSON.stringify(data) });
    const shown = () =>
        page.evaluate(async () => (await (await navigator.serviceWorker.ready).getNotifications()).map((n) => `${n.title} | ${n.body} | ${n.data.url}`));

    const event = { type: "club_event_created", language: "de", text: "Probe", club: "Musikverein", url: "/ui/clubs/1?section=termine&event=2", tag: "event-2" };
    // The browser drops a message while the worker is still starting, without telling.
    const deliverUntil = (data: object, expected: string) =>
        expect(async () => {
            await deliver(data);
            await expect.poll(shown, { timeout: 1500 }).toEqual([expected]);
        }).toPass({ timeout: 15_000 });
    await deliverUntil(event, "Neuer Termin: Probe | Musikverein | /ui/clubs/1?section=termine&event=2");
    await deliverUntil({ ...event, type: "club_event_cancelled" }, "Abgesagt: Probe | Musikverein | /ui/clubs/1?section=termine&event=2");
});
