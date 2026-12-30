import type { Page } from "@playwright/test";
import { test, expect } from "./fixtures";

test.use({ locale: "de-DE" });
test.beforeEach(({ api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
});

const pick = async (page: Page, label: string, option: string) => {
    await page.getByRole("combobox", { name: label, exact: true }).click();
    await page.getByRole("option", { name: option, exact: true }).click();
};
const titles = (page: Page) => page.locator("main").getByRole("listitem").getByRole("heading").allTextContents();

test("shows a scale with sounding and written key", async ({ page }) => {
    await page.goto("/ui/help");
    await page.getByRole("link", { name: /Tonleitern/ }).click();
    await expect(page.getByRole("heading", { level: 1, name: /Tonleitern/ })).toBeVisible();

    await pick(page, "Instrument", "Trompete / Flügelhorn in B");
    await pick(page, "Tonart", "Es-Dur");
    const keys = page.getByTestId("scale-keys");
    await expect(keys).toContainText("klingend Es-Dur = notiert F-Dur");
    await expect(keys).toContainText("klingend: 3 ♭ (b, es, as) · notiert: 1 ♭ (b)");
    expect((await titles(page)).slice(0, 8)).toEqual(["f¹", "g¹", "a¹", "b¹", "c²", "d²", "e²", "f²"]);

    // written b¹ sounds as¹ and is played with the first valve
    const b1 = page.getByRole("listitem").filter({ has: page.getByRole("heading", { name: "b¹", exact: true }) });
    await expect(b1.getByText("klingt as¹")).toBeVisible();
    await expect(b1.locator('[data-state="down"]')).toHaveCount(1);
    await expect(b1.locator('[data-key="1"][data-state="down"]')).toHaveCount(1);

    await page.getByRole("button", { name: "notiert" }).click();
    await expect(keys).toContainText("klingend Des-Dur = notiert Es-Dur");
});

test("melodic minor differs on the way down", async ({ page }) => {
    await page.goto("/ui/help/scales");
    await pick(page, "Instrument", "Oboe");
    await pick(page, "Leiter", "Moll (melodisch)");
    await pick(page, "Tonart", "c-Moll");
    await expect(page.getByTestId("scale-keys")).toContainText("klingend c-Moll = notiert c-Moll");
    expect((await titles(page)).slice(0, 8)).toEqual(["c¹", "d¹", "es¹", "f¹", "g¹", "a¹", "h¹", "c²"]);
    await page.getByRole("button", { name: "abwärts" }).click();
    expect((await titles(page)).slice(-8)).toEqual(["c²", "b¹", "as¹", "g¹", "f¹", "es¹", "d¹", "c¹"]);
});

test("transposes notes and keys between instruments", async ({ page }) => {
    await page.goto("/ui/help/scales");
    await page.getByRole("button", { name: "Transponierhilfe" }).click();
    await expect(page.getByText("Altsaxophon (Es) spielt")).toBeVisible();
    expect(await titles(page)).toEqual(["d¹", "a¹"]);
    await expect(page.getByText("Beides klingt als c¹.")).toBeVisible();
    await expect(page.getByText(/eine reine Quinte höher notiert/)).toBeVisible();

    await pick(page, "Nach", "B-Tuba");
    await expect(page.getByText(/Außerhalb der Grifftabelle/)).toBeVisible();

    await pick(page, "Nach", "Waldhorn in F");
    await page.getByRole("button", { name: "Tonart" }).click();
    await pick(page, "Notierte Tonart", "F-Dur");
    expect(await titles(page)).toEqual(["F-Dur", "B-Dur"]);
    await expect(page.getByText("Beides klingt in Es-Dur.")).toBeVisible();
});

test("fits a phone screen", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 800 });
    await page.goto("/ui/help/scales");
    const overflow = () => page.locator("main").evaluate((el) => el.scrollWidth - el.clientWidth);
    await expect(page.getByTestId("scale-keys")).toBeVisible();
    expect(await overflow()).toBe(0);
    await page.getByRole("button", { name: "Transponierhilfe" }).click();
    await expect(page.getByText("Beides klingt als c¹.")).toBeVisible();
    expect(await overflow()).toBe(0);
});
