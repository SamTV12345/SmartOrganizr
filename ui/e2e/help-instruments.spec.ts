import { test, expect } from "./fixtures";

test.use({ locale: "de-DE" });

test("opens the fingering chart from the sidebar", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await page.goto("/ui/dashboard");
    await page.getByRole("link", { name: "Instrumente" }).click();

    await expect(page.getByRole("heading", { name: "Instrumente" })).toBeVisible();
    await page.getByRole("link", { name: /Trompete/ }).click();
    await expect(page.getByRole("heading", { level: 1, name: /Trompete/ })).toBeVisible();

    // d¹ = valves 1 and 3
    const d1 = page.getByRole("listitem").filter({ has: page.getByRole("heading", { name: "d¹", exact: true }) });
    await expect(d1.locator('[data-state="down"]')).toHaveCount(2);
    await expect(d1.locator('[data-key="1"][data-state="down"]')).toHaveCount(1);
    await expect(d1.locator('[data-key="3"][data-state="down"]')).toHaveCount(1);
});

test("shows semitone and whole tone trills", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await page.goto("/ui/help/instruments/clarinet-boehm");
    await page.getByRole("button", { name: "Trillertabelle" }).click();
    await page.getByRole("button", { name: "Ganzton" }).click();

    // a¹-h¹ is played with the first side key
    const trill = page.getByRole("listitem").filter({ has: page.getByRole("heading", { name: "a¹ – h¹", exact: true }) });
    await expect(trill.getByText("Triller mit S 1")).toBeVisible();
    await expect(trill.locator('[data-key="a"][data-state="down"]')).toHaveCount(1);
    await expect(trill.locator('[data-key="s1"][data-state="trill"]')).toHaveCount(1);
});

test("fits a phone screen", async ({ page, api }) => {
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    await page.setViewportSize({ width: 375, height: 800 });
    for (const id of ["bassoon", "trombone"]) {
        await page.goto(`/ui/help/instruments/${id}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        const overflow = await page.locator("main").evaluate((el) => el.scrollWidth - el.clientWidth);
        expect(overflow).toBe(0);
    }
});
