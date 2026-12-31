import { readFileSync } from "node:fs";
import { test, expect } from "./fixtures";
import type { Page } from "@playwright/test";

// A photo of the first page fills in the form for a new piece.

const PHOTO = readFileSync("../api_go/omr/testdata/title.jpg");
const line = (text: string, y: number, height: number, x: number, width: number) => ({ text, confidence: 0.98, x, y, width, height });

const scan = async (page: Page) => {
    await page.goto("/ui/noteManagement/folders");
    await page.getByRole("button", { name: "Hinzufügen" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("radio", { name: "Stück" }).click();
    await dialog.locator('input[type="file"][capture]').first().setInputFiles({ name: "titel.jpg", mimeType: "image/jpeg", buffer: PHOTO });
    return dialog;
};

test.use({ locale: "de-DE" });
test.beforeEach(({ api }) => api.json("/v1/elements/parentDecks", []));

test("title, composer and arranger are filled in", async ({ page }) => {
    let type = "";
    await page.route("**/api/v1/text", (route) => {
        type = /Content-Type: (image\/\w+)/i.exec(route.request().postDataBuffer()!.toString("latin1"))?.[1] ?? "";
        return route.fulfill({
            json: {
                lines: [
                    line("2. Klarinette in B", 0.08, 0.018, 0.07, 0.2), line("Böhmischer Traum", 0.1, 0.03, 0.25, 0.5), line("Polka", 0.14, 0.02, 0.45, 0.1),
                    line("Norbert Gälle", 0.15, 0.017, 0.75, 0.15), line("arr. Siegfried Rundel", 0.17, 0.017, 0.7, 0.2),
                ],
            },
        });
    });
    const dialog = await scan(page);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue("Böhmischer Traum");
    await expect(dialog.getByLabel("Beschreibung")).toHaveValue("2. Klarinette in B\nPolka");
    await expect(dialog.getByRole("textbox", { name: "Komponist*in" })).toHaveValue("Norbert Gälle");
    await expect(dialog.getByRole("textbox", { name: "Arrangeur*in" })).toHaveValue("Siegfried Rundel");
    await expect(dialog.getByRole("spinbutton", { name: "Seitenzahl" })).toHaveValue("1");
    expect(type).toBe("image/jpeg");
});

test("without the networks on the server the browser reads itself", async ({ page }) => {
    test.setTimeout(60_000);
    const outside: string[] = [];
    await page.route("**/api/v1/text", (route) => route.fulfill({ status: 503, json: { error: "not configured" } }));
    await page.route(/jsdelivr|unpkg|tessdata/, (route) => {
        outside.push(route.request().url());
        return route.abort();
    });
    const dialog = await scan(page);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue(/Kurfürsten/, { timeout: 40_000 });
    expect(outside).toEqual([]);
});

test("a photo without text says so", async ({ page }) => {
    await page.route("**/api/v1/text", (route) => route.fulfill({ json: { lines: [] } }));
    const dialog = await scan(page);
    await expect(dialog.getByText("Auf diesem Bild wurde kein Text erkannt.")).toBeVisible();
});
