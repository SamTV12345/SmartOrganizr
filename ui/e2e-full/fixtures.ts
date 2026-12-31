import { test as base, expect } from "@playwright/test";
import { mockLogin } from "../e2e/fixtures";
import { seed, type Seed } from "./seed";

// The user the backend uses when it runs without SSO (see setupRouter.go).
const BACKEND_USER = "12345";

/** Requests that are allowed to fail: "nothing set up yet" is answered with 404. */
const EXPECTED_404 = ["/konzertmeister-url", "/users/calendar-token"];

type Fixtures = { problems: string[] };

/**
 * Real backend, real data. Every test also fails on a console error, an uncaught
 * exception or a failing request, whatever page it happens on.
 */
export const test = base.extend<Fixtures, { data: Seed }>({
    data: [
        async ({ playwright }, use) => {
            const request = await playwright.request.newContext({ baseURL: "http://localhost:8080" });
            await use(await seed(request));
            await request.dispose();
        },
        { scope: "worker" },
    ],
    problems: [
        async ({ page }, use) => {
            const problems: string[] = [];
            page.on("pageerror", (error) => problems.push(`exception: ${error.message}`));
            page.on("console", (message) => {
                // The browser logs failed requests as well; those are judged below.
                if (message.type() === "error" && !message.text().startsWith("Failed to load resource")) {
                    problems.push(`console: ${message.text().slice(0, 300)}`);
                }
            });
            page.on("response", (response) => {
                const url = response.url();
                const expected = response.status() === 404 && EXPECTED_404.some((path) => url.endsWith(path));
                if (response.status() >= 400 && !expected) {
                    problems.push(`${response.status()} ${response.request().method()} ${url}`);
                }
            });
            await mockLogin(page, BACKEND_USER);
            await use(problems);
            expect(problems).toEqual([]);
        },
        { auto: true },
    ],
});

export { expect };
