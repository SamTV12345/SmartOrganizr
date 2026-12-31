import { mockLogin } from "../e2e/fixtures";
import { test, expect } from "./fixtures";

test("a second device opens the piece the conductor opens", async ({ page, data, browser, baseURL }) => {
    const play = `/ui/play/event/${data.club.id}/${data.rehearsal.id}`;
    const context = await browser.newContext({ ignoreHTTPSErrors: true, locale: "de-DE", baseURL });
    const stand = await context.newPage();
    await mockLogin(stand, "12345");
    const piece = (p: typeof page) => p.getByTestId("player-status");

    await page.goto(play);
    await stand.goto(play);
    await expect(piece(stand)).toHaveText(/^Einspielen/);
    await expect(piece(page)).toHaveText(/^Einspielen/);

    await expect(page.getByRole("button", { name: "Schließen" }).first()).toBeHidden();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Dirigieren: Alle öffnen dasselbe Stück" }).click();
    await expect(stand.getByRole("button", { name: /^Du folgst/ })).toBeVisible();

    // Over the real event stream, so within a moment and in both directions.
    await page.keyboard.press("PageDown");
    await expect(piece(stand)).toHaveText(/^Second Suite in F/, { timeout: 2000 });
    await page.keyboard.press("PageUp");
    await expect(piece(stand)).toHaveText(/^Einspielen/, { timeout: 2000 });

    await page.getByRole("button", { name: "Dirigieren beenden" }).click();
    await expect(stand.getByRole("button", { name: /^Du folgst/ })).toBeHidden();
    await context.close();
});
