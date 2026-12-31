import { readFileSync } from "node:fs";
import { test, expect, type ApiMock } from "./fixtures";
import type { Page, Route } from "@playwright/test";

// Pieces get their pages from photos and PDFs, while they are created and afterwards.

const PHOTO = { name: "blatt.jpg", mimeType: "image/jpeg", buffer: readFileSync("../api_go/omr/testdata/title.jpg") };
const line = (text: string, y: number, height: number, x = 0.7, width = 0.2) => ({ text, confidence: 0.98, x, y, width, height });
const heading = (title: string, composer: string, arranger: string) => [line(title, 0.1, 0.03, 0.25, 0.5), line(composer, 0.15, 0.017), line(arranger, 0.17, 0.017)];
const NOTE = { id: "note-1", name: "Böhmischer Traum", type: "note", numberOfPages: 1, pdfAvailable: false, author: { id: "a", name: "Norbert Gälle" } };

/** Names of the files in a form, in order. */
const sentFiles = (route: Route) => [...route.request().postDataBuffer()!.toString("latin1").matchAll(/filename="([^"]+)"/g)].map((m) => m[1]);
const twoPages = async (page: Page) => {
    await page.setContent("<p>eins</p><p style='break-before:page'>zwei</p>");
    return { name: "stimme.pdf", mimeType: "application/pdf", buffer: await page.pdf({ format: "A4" }) };
};

const openForm = async (page: Page) => {
    await page.goto("/ui/noteManagement/folders");
    await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("radio", { name: "Stück" }).click();
    return dialog;
};
const mockCreating = async (page: Page, api: ApiMock) => {
    const folder = { id: "f1", name: "Polkas", type: "folder", elements: [] };
    api.json("/v1/elements/parentDecks", [folder]);
    api.json("/v1/elements/folders", { _embedded: { elementRepresentationModelList: [folder] }, page: { totalElements: 1, totalPages: 1, number: 0, size: 50 } });
    api.json("/v1/authors?", { _embedded: { authorRepresentationModelList: [] } });
    const server = { heading: heading("Böhmischer Traum", "Norbert Gälle", "Arrangement: Siegfried Rundel"), authors: [] as string[], notes: [] as Record<string, unknown>[], changed: 0, pages: [] as string[][], pagesStatus: 200 };
    await page.route("**/api/v1/text", (route) => route.fulfill({ json: { lines: server.heading } }));
    await page.route("**/api/v1/authors", (route) => {
        const { name } = route.request().postDataJSON();
        server.authors.push(name);
        return route.fulfill({ json: { id: `id-${name}`, name, extraInformation: "" } });
    });
    await page.route("**/api/v1/elements/notes", (route) => {
        server.notes.push(route.request().postDataJSON());
        return route.fulfill({ json: { ...NOTE, parent: folder } });
    });
    await page.route(`**/api/v1/elements/notes/${NOTE.id}`, (route) => {
        server.changed++;
        return route.fulfill({ json: { ...NOTE, parent: folder } });
    });
    await page.route(`**/api/v1/elements/notes/${NOTE.id}/pages*`, (route) => {
        server.pages.push(sentFiles(route));
        return route.fulfill({ status: server.pagesStatus, json: { ...NOTE, parent: folder, pdfAvailable: true } });
    });
    return server;
};
const chooseFolder = async (page: Page) => {
    await page.getByRole("dialog").getByPlaceholder("Übergeordneter Ordner").fill("Pol");
    await page.getByRole("dialog").getByRole("button", { name: "Polkas" }).click();
};

test.use({ locale: "de-DE" });

test("a piece is created from a PDF and photos, with its arranger", async ({ page, api }) => {
    const pdf = await twoPages(page);
    const server = await mockCreating(page, api);
    const dialog = await openForm(page);
    await dialog.getByLabel("Fotos oder PDF wählen").setInputFiles(pdf);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue("Böhmischer Traum");
    await expect(dialog.getByRole("textbox", { name: "Arrangeur*in" })).toHaveValue("Siegfried Rundel");
    await expect(dialog.getByRole("spinbutton", { name: "Seitenzahl" })).toHaveValue("2");

    await dialog.getByLabel("Foto aufnehmen").setInputFiles(PHOTO);
    const chosen = dialog.getByRole("list", { name: "Ausgewählte Seiten" }).getByRole("listitem");
    await expect(chosen).toHaveCount(2);
    await expect(dialog.getByRole("spinbutton", { name: "Seitenzahl" })).toHaveValue("3");
    await dialog.getByRole("button", { name: "blatt.jpg nach vorn" }).click();
    await expect(chosen.first()).toContainText("blatt.jpg");

    await chooseFolder(page);
    await dialog.getByRole("button", { name: "Speichern" }).click();
    await expect(dialog).toBeHidden();
    expect(server.authors).toEqual(["Norbert Gälle", "Siegfried Rundel"]);
    expect(server.notes).toEqual([expect.objectContaining({ name: "Böhmischer Traum", arrangerId: "id-Siegfried Rundel", numberOfPages: 3 })]);
    expect(server.pages).toEqual([["photo.jpg", "sheet.pdf"]]);
});

test("a failed upload can be repeated without a second piece", async ({ page, api }) => {
    const server = await mockCreating(page, api);
    server.pagesStatus = 500;
    const dialog = await openForm(page);
    await dialog.getByLabel("Foto aufnehmen").setInputFiles(PHOTO);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue("Böhmischer Traum");
    await chooseFolder(page);
    await dialog.getByRole("button", { name: "Speichern" }).click();
    await expect(dialog.getByRole("alert")).toContainText("Das Stück ist gespeichert, aber die Seiten fehlen noch.");

    server.pagesStatus = 200;
    await dialog.getByRole("button", { name: "Speichern" }).click();
    await expect(dialog).toBeHidden();
    expect(server.notes).toHaveLength(1);
    expect(server.changed).toBe(1);
    expect(server.pages).toHaveLength(2);
});

test("the next piece gets its own title and arranger", async ({ page, api }) => {
    const server = await mockCreating(page, api);
    const dialog = await openForm(page);
    await dialog.getByRole("checkbox", { name: /weiteres anlegen/ }).click();
    await dialog.getByLabel("Foto aufnehmen").setInputFiles(PHOTO);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue("Böhmischer Traum");
    await chooseFolder(page);
    await dialog.getByRole("button", { name: "Speichern" }).click();
    await expect.poll(() => server.pages.length).toBe(1);
    await expect(dialog.getByRole("list", { name: "Ausgewählte Seiten" })).toHaveCount(0);

    server.heading = heading("Danke Hansi", "James Last", "Arr.: Franz Watz");
    await dialog.getByLabel("Foto aufnehmen").setInputFiles(PHOTO);
    await expect(dialog.getByRole("textbox", { name: "Titel" })).toHaveValue("Danke Hansi");
    await expect(dialog.getByRole("textbox", { name: "Komponist*in" })).toHaveValue("James Last");
    await expect(dialog.getByRole("textbox", { name: "Arrangeur*in" })).toHaveValue("Franz Watz");
});

test("pages are added, moved and removed later", async ({ page, api }) => {
    const pdf = await twoPages(page);
    let note = { ...NOTE };
    const requests: unknown[] = [];
    api.json("/v1/elements/parentDecks", []);
    await page.route(`**/api/v1/elements/notes/${NOTE.id}`, (route) => route.fulfill({ json: { currentNote: note, index: 0 } }));
    await page.route(`**/api/v1/elements/${NOTE.id}/pdf`, (route) => route.fulfill({ contentType: "application/pdf", body: pdf.buffer }));
    await page.route(`**/api/v1/elements/notes/${NOTE.id}/pages*`, (route) => {
        const put = route.request().method() === "PUT";
        requests.push(put ? route.request().postDataJSON() : [new URL(route.request().url()).search, ...sentFiles(route)]);
        if (!put && requests.length === 1) return route.fulfill({ status: 422 });
        note = { ...note, pdfAvailable: true };
        return route.fulfill({ json: note });
    });
    await page.goto(`/ui/noteManagement/notes/${NOTE.id}`);
    await expect(page.getByText(/Noch keine Noten hinterlegt/)).toBeVisible();
    await page.getByRole("button", { name: "Seiten hinzufügen" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Fotos oder PDF wählen").setInputFiles([pdf, PHOTO, { name: "notiz.txt", mimeType: "text/plain", buffer: Buffer.from("x") }]);
    await expect(dialog.getByRole("alert")).toContainText("notiz.txt: Nur PDF, JPEG und PNG");
    await dialog.getByRole("button", { name: "Hochladen" }).click();
    await expect(dialog.getByText("Ein PDF ist beschädigt oder mit einem Passwort geschützt.")).toBeVisible();
    await dialog.getByRole("button", { name: "Hochladen" }).click();
    await expect(dialog).toBeHidden();

    await page.getByRole("button", { name: "Seiten hinzufügen" }).click();
    await dialog.getByRole("checkbox", { name: "Vorhandene Seiten ersetzen" }).click();
    await dialog.getByLabel("Foto aufnehmen").setInputFiles(PHOTO);
    await dialog.getByRole("button", { name: "Hochladen" }).click();
    await expect(dialog).toBeHidden();

    await page.getByRole("button", { name: "Seiten ordnen" }).click();
    await expect(page.locator("canvas")).toHaveCount(2);
    await expect(page.getByRole("button", { name: "Änderungen speichern" })).toBeDisabled();
    await page.getByRole("button", { name: "Seite 2 nach vorn" }).click();
    await page.getByRole("button", { name: "Änderungen speichern" }).click();
    await expect(page.getByRole("button", { name: "Seiten ordnen" })).toBeVisible();
    await page.getByRole("button", { name: "Seiten ordnen" }).click();
    await page.getByRole("button", { name: "Seite 1 löschen" }).click();
    await page.getByRole("button", { name: "Änderungen speichern" }).click();
    await expect.poll(() => requests).toEqual([
        ["", "photo.jpg", "sheet.pdf"], ["", "photo.jpg", "sheet.pdf"], ["?replace=true", "photo.jpg"], { order: [2, 1] }, { order: [2] },
    ]);
});
