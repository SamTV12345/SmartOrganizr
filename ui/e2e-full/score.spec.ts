import { readFileSync } from "node:fs";
import { test, expect } from "./fixtures";

// The real recognition, not a stand-in. It takes a while.
test.describe("Noten lesen", () => {
    const photo = "../api_go/omr/testdata/trumpet.jpg";
    const scoreCard = (page: import("@playwright/test").Page) => page.getByRole("img", { name: "Noten" });

    test("a crooked photo becomes clean sheet music", async ({ page, data }) => {
        test.setTimeout(300_000);
        await page.goto(`/ui/noteManagement/notes/${data.planets.id}`);
        await page.getByLabel("Fotos auswählen").setInputFiles(photo);
        // Leaving during the upload would cancel it, so the text only allows it afterwards.
        await expect(page.getByRole("status")).toContainText("du kannst die Seite solange verlassen", { timeout: 30_000 });
        // Reading goes on when the page is left.
        await page.goto("/ui/noteManagement/folders");
        await expect(page.getByRole("list", { name: "Ordner" })).toBeVisible();
        await page.goto(`/ui/noteManagement/notes/${data.planets.id}`);

        const notes = scoreCard(page).locator(".vf-stavenote");
        await expect(notes.first()).toBeVisible({ timeout: 240_000 });
        expect(await notes.count()).toBeGreaterThan(70);
        await expect(page.getByText(/Automatisch gelesen, Fehler sind möglich/)).toBeVisible();

        // Fits a phone as well: nothing sticks out.
        await page.setViewportSize({ width: 390, height: 800 });
        await expect.poll(() => scoreCard(page).evaluate((card) => card.querySelector("svg")!.getBoundingClientRect().width <= card.clientWidth + 1)).toBe(true);

        // A correction is still there after loading the page again.
        await page.setViewportSize({ width: 1280, height: 900 });
        const count = await notes.count();
        await page.getByRole("button", { name: "Korrigieren" }).click();
        await page.keyboard.press("ArrowRight");
        await page.getByRole("button", { name: "Note einfügen" }).click();
        await expect(page.getByText("Gespeichert", { exact: true })).toBeVisible();
        await page.reload();
        await expect(notes).toHaveCount(count + 1);

        await page.getByRole("button", { name: "Noten entfernen" }).click();
        await page.getByRole("alertdialog").getByRole("button", { name: "Noten entfernen" }).click();
        await expect(scoreCard(page)).toHaveCount(0);
        await page.reload();
        await expect(page.getByRole("button", { name: "Fotos auswählen" })).toBeVisible();
        await expect(scoreCard(page)).toHaveCount(0);
    });

    test("the stored PDF can be read as well", async ({ page, data, request }) => {
        test.setTimeout(300_000);
        await page.setContent(`<img style="width:100%" src="data:image/jpeg;base64,${readFileSync(photo).toString("base64")}">`);
        const pdf = await page.pdf({ format: "A4" });
        await request.post(`http://localhost:8080/api/v1/elements/${data.march.id}/pdf`, { data: pdf });
        await page.goto(`/ui/noteManagement/notes/${data.march.id}`);
        await page.getByRole("button", { name: "Aus dem PDF lesen" }).click();
        await expect(scoreCard(page).locator(".vf-stavenote").nth(70)).toBeVisible({ timeout: 240_000 });

        // On the music stand: the PDF first, the read notes on request.
        await page.getByRole("button", { name: "Spielen", exact: true }).first().click();
        await expect(page.locator("canvas")).toHaveCount(1);
        // The toolbar hides by itself after a moment; Escape brings it back.
        await expect(page.getByRole("button", { name: "Gelesene Noten zeigen" })).toBeHidden();
        await page.keyboard.press("Escape");
        await page.getByRole("button", { name: "Gelesene Noten zeigen" }).click();
        await expect(scoreCard(page).locator(".vf-stavenote").nth(70)).toBeAttached();
        await expect(page.locator("canvas")).toHaveCount(0);
    });

    test("a picture without notes says so", async ({ page, data }) => {
        await page.goto(`/ui/noteManagement/notes/${data.suite.id}`);
        await page.getByLabel("Fotos auswählen").setInputFiles({
            name: "leer.png", mimeType: "image/png",
            buffer: readFileSync("public/icons/icon-192.png"),
        });
        await expect(page.getByRole("alert")).toContainText("keine Notenzeilen gefunden", { timeout: 55_000 });
    });

    test("a part of the club is read once and transposed", async ({ page, data, request }) => {
        test.setTimeout(300_000);
        await page.setContent(`<img style="width:100%" src="data:image/jpeg;base64,${readFileSync(photo).toString("base64")}">`);
        const pdf = await page.pdf({ format: "A4" });
        const scores = `http://localhost:8080/api/v1/clubs/${data.club.id}/scores`;
        const piece = await (await request.post(scores, { data: { title: "Trompetenstück" } })).json();
        await request.post(`${scores}/${piece.id}/parts`, {
            multipart: { name: "1. Trompete in B", file: { name: "trompete.pdf", mimeType: "application/pdf", buffer: pdf } },
        });

        await page.goto(`/ui/clubs/${data.club.id}?section=notenarchiv`);
        await page.getByRole("button", { name: /Trompetenstück/ }).click();
        await page.getByRole("button", { name: "Alle Stimmen lesen" }).click();
        await page.getByRole("link", { name: "Noten: 1. Trompete in B" }).click({ timeout: 240_000 });
        const notes = scoreCard(page).locator(".vf-stavenote");
        await expect(notes.nth(70)).toBeVisible();

        await page.getByRole("button", { name: "Transponieren" }).click();
        await page.getByRole("group", { name: "Du spielst" }).getByRole("button", { name: "Es" }).click();
        await expect(page.getByText(/Transponiert für dein Instrument/)).toBeVisible();
        await expect(notes.nth(70)).toBeVisible();
        await page.getByRole("button", { name: "Spielen", exact: true }).click();
        await expect(page.getByRole("img", { name: "Noten" }).locator("svg:visible")).not.toHaveCount(0);
    });
});
