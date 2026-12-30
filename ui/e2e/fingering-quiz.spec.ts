import type { Page } from "@playwright/test";
import { test, expect } from "./fixtures";

test.use({ locale: "de-DE" });

// With Math.random() = 0 the trumpet round starts with d¹, e¹, f¹.
const stubRandom = (page: Page) => page.addInitScript(() => (Math.random = () => 0));
const noteName = (page: Page) => page.getByTestId("quiz-note-name");
const valve = (page: Page, number: number) => page.getByRole("button", { name: `Ventil ${number}` });

test("checks a right and a wrong answer and repeats the missed notes", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await stubRandom(page);
    await page.goto("/ui/help/instruments/trumpet");
    await page.getByRole("link", { name: "Griffquiz" }).click();
    await page.getByRole("button", { name: "Quiz starten" }).click();

    // Right: d¹ = 1 and 3
    await expect(page.getByText("Frage 1 von 10")).toBeVisible();
    await expect(noteName(page)).toHaveText("d¹");
    await valve(page, 1).click();
    await valve(page, 3).focus();
    await page.keyboard.press("Space");
    await expect(valve(page, 3)).toHaveAttribute("aria-pressed", "true");
    await page.getByRole("button", { name: "Prüfen" }).click();
    await expect(page.getByText("Richtig!")).toBeVisible();
    await expect(page.getByText("Richtiger Griff")).toBeHidden();
    await page.getByRole("button", { name: "Weiter" }).click();

    // Wrong: e¹ = 1 and 2, answered with 3; the name stays hidden until checked
    await page.getByRole("checkbox", { name: "Notennamen zeigen" }).click();
    await expect(noteName(page)).toBeEmpty();
    await valve(page, 3).click();
    await page.getByRole("button", { name: "Prüfen" }).click();
    await expect(page.getByText("Leider falsch.")).toBeVisible();
    await expect(noteName(page)).toHaveText("e¹");
    await expect(page.getByRole("figure").filter({ hasText: "Dein Griff" }).getByRole("img", { name: "Ventil 3", exact: true })).toBeVisible();
    await expect(
        page.getByRole("figure").filter({ hasText: "Richtiger Griff" }).getByRole("img", { name: "Ventil 1, Ventil 2", exact: true }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Weiter" }).click();

    // The rest is answered wrong with all three valves, which fits none of these notes.
    for (let question = 3; question <= 10; question++) {
        await expect(page.getByText(`Frage ${question} von 10`)).toBeVisible();
        for (const number of [1, 2, 3]) await valve(page, number).click();
        await page.getByRole("button", { name: "Prüfen" }).click();
        await page.getByRole("button", { name: question < 10 ? "Weiter" : "Zum Ergebnis" }).click();
    }
    await expect(page.getByText("1 von 10 richtig")).toBeVisible();
    const missed = await page.locator("main").getByRole("listitem").count();
    await page.getByRole("button", { name: "Falsche Töne wiederholen" }).click();
    await expect(page.getByText(`Frage 1 von ${missed}`)).toBeVisible();
});

test("enters half covered holes and one slide position", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await page.goto("/ui/help/instruments/oboe/quiz");
    await page.getByRole("button", { name: "Quiz starten" }).click();
    const hole = page.getByRole("button", { name: "Finger 1" });
    for (const state of ["true", "mixed", "false"]) {
        await hole.click();
        await expect(hole).toHaveAttribute("aria-pressed", state);
    }

    await page.goto("/ui/help/instruments/trombone/quiz");
    await page.getByRole("button", { name: "Quiz starten" }).click();
    const positions = page.getByRole("button", { name: /^Position/ });
    await expect(positions).toHaveCount(7);
    await page.getByRole("button", { name: "Position 4" }).click();
    await expect(page.getByRole("button", { name: /^Position/, pressed: true })).toHaveCount(1);
    await expect(page.getByRole("button", { name: "Position 4" })).toHaveAttribute("aria-pressed", "true");
});

test("has large touch targets on a phone", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await page.setViewportSize({ width: 375, height: 800 });
    for (const id of ["bassoon", "trombone"]) {
        await page.goto(`/ui/help/instruments/${id}/quiz`);
        await page.getByRole("button", { name: "Quiz starten" }).click();
        const keys = page.getByRole("group", { name: "Griff eingeben" }).getByRole("button");
        await expect(keys.first()).toBeVisible();
        for (const key of await keys.all()) {
            const box = (await key.boundingBox())!;
            expect(Math.min(box.width, box.height)).toBeGreaterThanOrEqual(40);
        }
        expect(await page.locator("main").evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(0);
    }
});
