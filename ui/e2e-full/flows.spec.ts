import { readFileSync } from "node:fs";
import { collection } from "../e2e/collectionPdf";
import { test, expect } from "./fixtures";

test.describe("Noten", () => {
    test("a folder lists its pieces with composer and arranger", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Märsche ${data.run}` }).click();
        const row = page.getByRole("listitem").filter({ hasText: `Alte Kameraden ${data.run}` }).last();
        await expect(row).toContainText(`Carl Teike ${data.run}, arr. Hans Bearbeiter ${data.run}`);
        // Saved without a file, so there is nothing to look at.
        await expect(row.getByRole("button", { name: "Seiten hinzufügen" })).toBeVisible();
        await expect(row.getByRole("button", { name: "PDF anzeigen" })).toHaveCount(0);
        await row.getByRole("link").click();
        await expect(page.getByRole("heading", { level: 1 })).toHaveText(`Alte Kameraden ${data.run}`);
        await expect(page.getByText(/^1$/)).toBeVisible();
    });

    test("subfolders load on demand and an empty folder says so", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        const folders = page.getByRole("list", { name: "Ordner" });
        await folders.getByRole("button", { name: `Konzertstücke ${data.run}` }).click();
        await expect(page.getByText(`Second Suite in F ${data.run}`)).toHaveCount(0);
        await page.getByRole("button", { name: `Suiten ${data.run} auf- oder zuklappen` }).click();
        await expect(page.getByText(`Second Suite in F ${data.run}`)).toBeVisible();
        await folders.getByRole("button", { name: `Leer ${data.run}` }).click();
        await expect(page.getByText("Dieser Ordner ist leer.")).toBeVisible();
    });

    test("editing keeps the piece, its composer and the folder content", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Konzertstücke ${data.run}` }).click();
        await page.getByRole("button", { name: `Jupiter ${data.run} bearbeiten` }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByLabel("Beschreibung").fill("Aus den Planeten");
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        await expect(page.getByRole("listitem").filter({ hasText: `Jupiter ${data.run}` }).last()).toContainText(`Gustav Holst ${data.run}`);

        // Renaming the folder used to make it look empty.
        await page.getByRole("button", { name: `Konzertstücke ${data.run} bearbeiten` }).click();
        await dialog.getByLabel("Beschreibung").fill("Mappe 2");
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        await expect(page.getByRole("link", { name: `Jupiter ${data.run}` })).toBeVisible();
    });

    test("a piece can be deleted, even when a concert contains it", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Löschen ${data.run}` }).click();
        const pieces = page.getByRole("link", { name: /^Weg \d/ });
        await expect(pieces).toHaveCount(3);
        await page.getByRole("button", { name: `Weg 1 ${data.run} bearbeiten` }).click();
        await page.getByRole("button", { name: "Stück löschen" }).click();
        const question = page.getByRole("alertdialog");
        await expect(question).toContainText(`„Weg 1 ${data.run}“ löschen?`);
        await question.getByRole("button", { name: "Abbrechen" }).click();
        await expect(question).toHaveCount(0);
        await page.getByRole("button", { name: "Stück löschen" }).click();
        await question.getByRole("button", { name: "Stück löschen" }).click();
        await expect(page.getByRole("dialog")).toHaveCount(0);
        await expect(pieces).toHaveCount(2);

        await page.getByRole("link", { name: `Weg 2 ${data.run}` }).click();
        await page.getByRole("button", { name: "Stück löschen" }).click();
        await question.getByRole("button", { name: "Stück löschen" }).click();
        await expect(page).toHaveURL(/noteManagement\/notes$/);
        await expect(page.getByText(`Weg 3 ${data.run}`).first()).toBeVisible();
        await expect(page.getByText(`Weg 2 ${data.run}`)).toHaveCount(0);

        // A whole folder goes as well when one of its pieces is in a concert.
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Löschen ${data.run}` }).click();
        await page.getByRole("button", { name: `Löschen ${data.run} bearbeiten` }).click();
        await page.getByRole("button", { name: "Ordner löschen" }).click();
        await question.getByRole("button", { name: "Ordner löschen" }).click();
        await expect(page.getByRole("dialog")).toHaveCount(0);
        await expect(page.getByText(`Löschen ${data.run}`)).toHaveCount(0);
        await page.reload();
        await expect(page.getByRole("list", { name: "Ordner" })).toBeVisible();
        await expect(page.getByText(`Löschen ${data.run}`)).toHaveCount(0);
    });

    test("an uploaded PDF can be opened afterwards and the folder stays filled", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Konzertstücke ${data.run}` }).click();
        const row = page.getByRole("listitem").filter({ hasText: `Jupiter ${data.run}` }).last();
        await row.getByRole("button", { name: "Seiten hinzufügen" }).click();
        await page.getByLabel("Fotos oder PDF wählen").setInputFiles("../api_go/omr/testdata/title.jpg");
        await page.getByRole("button", { name: "Hochladen" }).click();
        await expect(row.getByRole("button", { name: "PDF anzeigen" })).toBeVisible();
    });

    test("a piece created from a photo can be played, and gets more pages later", async ({ page, data }) => {
        test.setTimeout(120_000);
        const photo = "../api_go/omr/testdata/title.jpg";
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByRole("radio", { name: "Stück" }).click();
        await dialog.getByLabel("Foto aufnehmen").setInputFiles(photo);
        // Read by the real network.
        await expect(dialog.getByLabel("Titel")).toHaveValue(/Kurfürsten/, { timeout: 40_000 });
        await dialog.getByLabel("Titel").fill(`Reitermarsch ${data.run}`);
        await dialog.getByLabel("Komponist*in", { exact: true }).fill(`Cuno Graf von Moltke ${data.run}`);
        await dialog.getByLabel("Arrangeur*in", { exact: true }).fill(`Hans Bearbeiter ${data.run}`);
        await dialog.getByLabel("Übergeordneter Ordner").fill(`Suiten ${data.run}`);
        await dialog.getByRole("button", { name: `Suiten ${data.run}` }).click();
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden({ timeout: 15_000 });

        await page.goto("/ui/noteManagement/notes");
        await page.getByPlaceholder("Titel suchen…").fill(`Reitermarsch ${data.run}`);
        await page.getByText(`Reitermarsch ${data.run}`).locator("visible=true").first().click();
        await expect(page.getByText(`Hans Bearbeiter ${data.run}`).first()).toBeVisible();
        await page.getByRole("button", { name: "Seiten hinzufügen" }).click();
        await page.getByLabel("Fotos oder PDF wählen").setInputFiles([photo, photo]);
        await page.getByRole("button", { name: "Hochladen" }).click();
        await expect(page.getByRole("dialog")).toBeHidden({ timeout: 15_000 });
        await page.getByRole("button", { name: "Seiten ordnen" }).click();
        await expect(page.locator("canvas")).toHaveCount(3);
        await page.getByRole("button", { name: "Seite 3 löschen" }).click();
        await page.getByRole("button", { name: "Änderungen speichern" }).click();
        await page.getByRole("button", { name: "Spielen", exact: true }).click();
        await expect(page.getByTestId("player-status")).toHaveText(/Seiten? 1(–2)?\/2/);
        await expect(page.locator("canvas").first()).toBeVisible();
    });

    test("editing a piece in the folder keeps its arranger", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Märsche ${data.run}` }).click();
        await page.getByRole("button", { name: `Alte Kameraden ${data.run} bearbeiten` }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByLabel("Beschreibung").fill("Marsch");
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        await page.goto(`/ui/noteManagement/notes/${data.march.id}`);
        await expect(page.locator("main").getByText("Marsch", { exact: true })).toBeVisible();
        await expect(page.locator("main").getByText(`Hans Bearbeiter ${data.run}`).first()).toBeVisible();
    });

    test("the composer of a piece can be changed", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Konzertstücke ${data.run}` }).click();
        await page.getByRole("button", { name: `Jupiter ${data.run} bearbeiten` }).click();
        const dialog = page.getByRole("dialog");
        const composer = dialog.getByLabel("Komponist*in", { exact: true });
        await expect(composer).toHaveValue(`Gustav Holst ${data.run}`);
        await composer.fill(`Carl Teike ${data.run}`);
        await dialog.getByRole("button", { name: `Carl Teike ${data.run}` }).click();
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        await page.reload();
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Konzertstücke ${data.run}` }).click();
        await expect(page.getByRole("listitem").filter({ hasText: `Jupiter ${data.run}` }).last()).toContainText(`Carl Teike ${data.run}`);
    });

    test("a new piece needs a folder and shows up there with its new composer", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("list", { name: "Ordner" }).getByRole("button", { name: `Leer ${data.run}` }).click();
        await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByRole("radio", { name: "Stück" }).click();
        await dialog.getByLabel("Titel").fill(`Abel Tasman ${data.run}`);
        await dialog.getByLabel("Seitenzahl").fill("4");
        await dialog.getByLabel("Komponist*in", { exact: true }).fill(`Alexander Pfluger ${data.run}`);
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog.getByText("Dieses Feld ist erforderlich.")).toBeVisible();

        await dialog.getByLabel("Übergeordneter Ordner").fill(`Leer ${data.run}`);
        await dialog.getByRole("button", { name: `Leer ${data.run}` }).click();
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        const row = page.getByRole("listitem").filter({ hasText: `Abel Tasman ${data.run}` }).last();
        await expect(row).toContainText(`Alexander Pfluger ${data.run}`);
    });

    test("the search shows composers on a phone too", async ({ page, data }) => {
        await page.setViewportSize({ width: 375, height: 780 });
        await page.goto("/ui/noteManagement/notes");
        await page.getByPlaceholder("Titel suchen…").fill(`Alte Kameraden ${data.run}`);
        await expect(page.getByText(`Carl Teike ${data.run}, arr. Hans Bearbeiter ${data.run}`).locator("visible=true")).toBeInViewport({ ratio: 1 });
    });

    test("a new composer appears in the list right away", async ({ page, data }) => {
        await page.goto(`/ui/noteManagement/authors?name=${data.run}`);
        await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByLabel("Name").fill(`Jacob de Haan ${data.run}`);
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        await expect(page.getByRole("button", { name: `Jacob de Haan ${data.run}` })).toBeVisible();
    });

    test("composers can be found and corrected", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/authors");
        await page.getByPlaceholder("Namen suchen…").fill(`Gustav Holst ${data.run}`);
        await page.getByRole("button", { name: `Gustav Holst ${data.run}` }).click();
        const dialog = page.getByRole("dialog", { name: "Komponist*in bearbeiten" });
        await expect(dialog.getByLabel("Name")).toHaveValue(`Gustav Holst ${data.run}`);
        await dialog.getByLabel("Weitere Informationen").fill("1874–1934");
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(page.getByRole("cell", { name: "1874–1934" }).first()).toBeVisible();
    });

    test("a concert shows date, venue and its pieces with composers", async ({ page, data }) => {
        await page.goto("/ui/noteManagement/concerts");
        const concert = page.locator("div.rounded-2xl").filter({ has: page.locator(`input[value="Neujahrskonzert ${data.run}"]`) });
        await expect(concert).toContainText("Glückauf-Halle");
        await expect(concert).toContainText(/\d+\. \w+ \d{4}/);
        await concert.getByRole("button", { name: "Enthaltene Stücke" }).click();
        await expect(concert).toContainText(`Alte Kameraden ${data.run}`);
        await expect(concert).toContainText(`Carl Teike ${data.run}`);
        await concert.getByLabel("Stück zum Konzert hinzufügen").fill("Jupiter");
        await concert.getByRole("button", { name: `Jupiter ${data.run}` }).click();
        await page.reload();
        await concert.getByRole("button", { name: "Enthaltene Stücke" }).click();
        await expect(concert).toContainText(`Jupiter ${data.run}`);
    });

    test("the title of the add-concert dialog is readable", async ({ page }) => {
        await page.goto("/ui/noteManagement/concerts");
        await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
        const title = page.getByRole("heading", { name: "Konzert hinzufügen" });
        const [text, background] = await title.evaluate((element) => {
            const box = element.closest(".bg-popover") as HTMLElement;
            return [getComputedStyle(element).color, getComputedStyle(box).backgroundColor];
        });
        expect(text).not.toBe(background);
    });
});

test.describe("Verein", () => {
    test("the header names the club's type, address and role", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}`);
        const header = page.locator("main header").first();
        await expect(header).toContainText("Musikverein · Rolle: Leiter · 1 Mitglied");
        await expect(header).toContainText("Hauptstraße 7, 66359 Bous, DE");
    });

    test("event cards show type, end date and year where they matter", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}?section=termine`);
        const card = (name: string) => page.getByTestId("club-event").filter({ hasText: `${name} ${data.run}` });
        await expect(card("Generalprobe")).toContainText(/Probe, 19:30 – 21:30/);
        await expect(card("Probenwochenende")).toContainText(/09:30 – \w{2} \d+\. .+, 16:30/);
        await expect(card("Jahreskonzert")).toContainText(data.nextYear.startYear);
    });

    test("an answer is saved, and a reason disappears with a yes", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}?section=termine&event=${data.show.id}`);
        const card = page.getByTestId("club-event").filter({ hasText: `Festkonzert ${data.run}` });
        await card.getByRole("button", { name: "Absagen", exact: true }).click();
        await card.getByLabel("Grund (optional)").fill("krank");
        await card.getByLabel("Grund (optional)").blur();
        await expect(card).toContainText("1 abgesagt");
        await page.reload();
        await expect(card.getByLabel("Grund (optional)")).toHaveValue("krank");

        await card.getByRole("button", { name: "Zusagen" }).click();
        await expect(card).toContainText("1 zugesagt");
        await page.reload();
        await expect(card.getByRole("button", { name: "Zusagen" })).toHaveAttribute("aria-pressed", "true");
        await card.getByRole("button", { name: "Rückmeldungen anzeigen" }).click();
        await expect(card.getByRole("listitem").filter({ hasText: "test test" })).toContainText("Zusage");
        await expect(card).not.toContainText("krank");
    });

    test("an event can be created, cancelled, reinstated and deleted", async ({ page, data }) => {
        const name = `Ständchen ${data.run}`;
        await page.goto(`/ui/clubs/${data.club.id}?section=termine`);
        await page.getByRole("button", { name: "Termin anlegen" }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByLabel("Titel").fill(name);
        await dialog.getByLabel("Beginn").fill("2031-06-01T11:00");
        await dialog.getByRole("button", { name: "Speichern" }).click();
        await expect(dialog).toBeHidden();
        const card = page.getByTestId("club-event").filter({ hasText: name });
        await card.getByRole("button", { name }).click();
        await card.getByRole("button", { name: "Termin absagen" }).click();
        await expect(card.getByText("Abgesagt", { exact: true })).toBeVisible();
        await card.getByRole("button", { name: "Absage aufheben" }).click();
        await expect(card.getByText("Abgesagt", { exact: true })).toHaveCount(0);
        await card.getByRole("button", { name: "Termin löschen" }).click();
        await page.getByRole("alertdialog").getByRole("button", { name: "Termin löschen" }).click();
        await expect(card).toHaveCount(0);
    });

    test("past events contain nothing that is still to come", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}?section=termine`);
        await expect(page.getByTestId("club-event").first()).toBeVisible();
        await page.getByRole("button", { name: "Vergangen" }).click();
        await expect(page.getByText("Keine Termine.")).toBeVisible();
    });

    test("a program takes pieces from the library and keeps them", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}?section=programm&event=${data.show.id}`);
        await page.getByLabel("Stück hinzufügen").fill("Second Suite");
        await page.getByRole("button", { name: new RegExp(`Second Suite in F ${data.run}`) }).click();
        await page.getByRole("button", { name: "Speichern" }).click();
        await expect(page.getByText("Programm gespeichert.")).toBeVisible();
        await page.goto(`/ui/clubs/${data.club.id}?section=termine&event=${data.show.id}`);
        await expect(page.getByTestId("club-event").filter({ hasText: `Festkonzert ${data.run}` })).toContainText(`Second Suite in F ${data.run}`);
    });

    test("voting in a poll counts", async ({ page, data }) => {
        await page.goto(`/ui/clubs/${data.club.id}?section=umfragen`);
        await page.getByText("Ja", { exact: true }).click();
        await page.getByRole("button", { name: "Abstimmen" }).click();
        await expect(page.getByText("1 Stimme insgesamt")).toBeVisible();
    });
});

test("start page: links lead to the event they name", async ({ page, data }) => {
    await page.goto("/ui/dashboard");
    await page.getByRole("link", { name: new RegExp(`Probenwochenende ${data.run}`) }).first().click();
    await expect(page.getByRole("button", { name: `Probenwochenende ${data.run}` })).toHaveAttribute("aria-expanded", "true");
});

test("special characters in names stay readable", async ({ page, data, request }) => {
    const name = `Walzer & Polka ${data.run}`;
    await request.post("http://localhost:8080/api/v1/elements/folders", { data: { name, description: "" } });
    await page.goto(`/ui/inventory`);
    const row = page.locator("div.rounded-lg").filter({ hasText: name }).last();
    await row.getByRole("button", { name: "Inventur starten" }).click();
    await expect(page.getByText(`Inventur: ${name}`)).toBeVisible();
});

test.describe("Titelseite fotografieren", () => {
    // Dark and tilted, with staves below the text.
    const photo = "../api_go/omr/testdata/title.jpg";

    test("a new piece gets title, composer and arranger", async ({ page }) => {
        await page.goto("/ui/noteManagement/folders");
        await page.getByRole("button", { name: "Hinzufügen", exact: true }).click();
        const dialog = page.getByRole("dialog");
        await dialog.getByRole("radio", { name: "Stück" }).click();
        await dialog.locator('input[type="file"][capture]').first().setInputFiles(photo);
        const field = (name: string) => dialog.getByRole("textbox", { name });
        await expect(field("Titel")).toHaveValue("Des Großen Kurfürsten Reitermarsch", { timeout: 30_000 });
        await expect(field("Komponist*in")).toHaveValue("Cuno Graf von Moltke");
        await expect(field("Arrangeur*in")).toHaveValue("Friedrich Deisenroth");
        await expect(field("Beschreibung")).toHaveValue("1. Posaune in C\nAM II, 72");
    });

    test("the inventory finds the piece by its photo", async ({ page, data, request }) => {
        const api = "http://localhost:8080/api/v1";
        const folder = await (await request.post(`${api}/elements/folders`, { data: { name: `Reiter ${data.run}`, description: "" } })).json();
        for (const name of ["Des Großen Kurfürsten Reitermarsch", "Kaiserjägermarsch"]) {
            await request.post(`${api}/elements/notes`, { data: { name, description: "", numberOfPages: 1, parentId: folder.id, authorId: data.teike.id } });
        }
        await page.goto("/ui/inventory");
        await page.locator("div.rounded-lg").filter({ hasText: `Reiter ${data.run}` }).last().getByRole("button", { name: "Inventur starten" }).click();
        await page.locator('input[type="file"]').setInputFiles({ name: "a.jpg", mimeType: "image/jpeg", buffer: readFileSync(photo) });
        await expect(page.getByText("Des Großen Kurfürsten Reitermarsch").first()).toBeVisible({ timeout: 30_000 });
        await expect(page.getByText("Kaiserjägermarsch")).toHaveCount(0);
    });
});

test.describe("Notenarchiv", () => {
    test("a scan with all parts becomes one PDF per part", async ({ page, data, browser }) => {
        test.setTimeout(120_000);
        await page.goto(`/ui/clubs/${data.club.id}?section=notenarchiv`);
        await page.getByPlaceholder("Titel des Werks").fill(`Trumpet Voluntary ${data.run}`);
        await page.getByRole("button", { name: "Werk anlegen" }).click();
        await page.getByLabel("Sammel-PDF aufteilen").setInputFiles({ name: "Satz.pdf", mimeType: "application/pdf", buffer: await collection(browser, true) });
        await page.getByRole("button", { name: "4 Stimmen hochladen" }).click({ timeout: 90_000 });
        const parts = page.getByTestId("score-part");
        await expect(parts).toHaveCount(4);
        const names = () => parts.getByRole("textbox").evaluateAll((inputs) => inputs.map((input) => (input as HTMLInputElement).value));
        expect(await names()).toEqual(["Flute", "1st Clarinet in Bb", "2. Klarinette in B", "Horn in F"]);

        // Each part holds its own pages and nothing else.
        const base = `/api/v1/clubs/${data.club.id}/scores`;
        const { id } = (await (await page.request.get(base)).json()).find((score: { title: string }) => score.title === `Trumpet Voluntary ${data.run}`);
        const { parts: stored } = await (await page.request.get(`${base}/${id}`)).json();
        const pictures: number[] = [];
        for (const part of stored) {
            const pdf = (await (await page.request.get(`${base}/${id}/parts/${part.id}/pdf`)).body()).toString("latin1");
            expect(pdf.startsWith("%PDF-")).toBe(true);
            pictures.push(pdf.match(/\/Subtype\s*\/Image/g)?.length ?? 0);
        }
        expect(pictures.map((count) => count / pictures[0])).toEqual([1, 2, 2, 1]);
    });
});

test("a device for push notifications is stored, used and forgotten", async ({ page }) => {
    // The browser's part is replaced; key, encryption and storage are real.
    await page.addInitScript(() => {
        const subscribe = async () => {
            const pair = await crypto.subtle.generateKey({ name: "ECDH", namedCurve: "P-256" }, true, ["deriveBits"]);
            const encode = (bytes: ArrayBuffer | Uint8Array) => btoa(String.fromCharCode(...new Uint8Array(bytes as ArrayBuffer))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=/g, "");
            const keys = { p256dh: encode(await crypto.subtle.exportKey("raw", pair.publicKey)), auth: encode(crypto.getRandomValues(new Uint8Array(16))) };
            const endpoint = "https://push.invalid/device";
            return { endpoint, toJSON: () => ({ endpoint, keys }), unsubscribe: async () => true };
        };
        const registration = { pushManager: { getSubscription: async () => null, subscribe } } as unknown as ServiceWorkerRegistration;
        navigator.serviceWorker.getRegistration = async () => registration;
        Object.defineProperty(navigator.serviceWorker, "ready", { value: Promise.resolve(registration) });
        Notification.requestPermission = async () => "granted";
    });
    await page.goto("/ui/profile/edit");
    await page.getByRole("button", { name: "Benachrichtigungen einschalten" }).click();
    const messages = page.getByRole("checkbox", { name: "Neue Nachrichten" });
    await expect(messages).toBeChecked();
    await messages.click();
    await expect(messages).not.toBeChecked();
    await page.getByRole("button", { name: "Ausschalten" }).click();
    await expect(page.getByRole("button", { name: "Benachrichtigungen einschalten" })).toBeVisible();
});
