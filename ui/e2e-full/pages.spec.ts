import type { Page } from "@playwright/test";
import { test, expect } from "./fixtures";
import type { Seed } from "./seed";

// Every page shows the data that is really there. One entry per page, with the
// facts a user would miss first.
type PageCase = { name: string; path: (data: Seed) => string; shows: (data: Seed) => string[] };

const club = (section: string) => (data: Seed) => `/clubs/${data.club.id}?section=${section}`;

const PAGES: PageCase[] = [
    { name: "Start", path: () => "/dashboard", shows: ({ run }) => ["Hallo Erika", `Generalprobe ${run}`, `Uniformen mitbringen ${run}`] },
    { name: "Meine Termine", path: () => "/myDates", shows: ({ run }) => [`Generalprobe ${run}`, `Festkonzert ${run}`] },
    { name: "Nachrichten", path: () => "/myMessages", shows: () => ["Neuen Chat starten"] },
    { name: "Notensuche", path: () => "/noteManagement/notes", shows: ({ run }) => [`Alte Kameraden ${run}`, `Carl Teike ${run}`, `Märsche ${run}`] },
    { name: "Komponist*innen", path: ({ run }) => `/noteManagement/authors?name=${run}`, shows: ({ run }) => [`Gustav Holst ${run}`, `Carl Teike ${run}`, `Hans Bearbeiter ${run}`] },
    { name: "Import/Export", path: () => "/noteManagement/io", shows: () => ["Ordner exportieren"] },
    {
        name: "Stück",
        path: ({ march }) => `/noteManagement/notes/${march.id}`,
        shows: ({ run }) => [`Alte Kameraden ${run}`, `Carl Teike ${run}`, `Hans Bearbeiter ${run}`, `Märsche ${run}`],
    },
    { name: "Inventur", path: () => "/inventory", shows: ({ run }) => [`Märsche ${run}`, "Loses Blatt gefunden?"] },
    { name: "Profil", path: () => "/profile/edit", shows: () => ["Persönliche Daten", "Kalender-Feed"] },
    { name: "Verein erstellen", path: () => "/createClub", shows: () => ["Name des Vereins"] },
    { name: "Instrumente", path: () => "/help", shows: () => ["Querflöte", "Posaune"] },
    { name: "Tonleitern", path: () => "/help/scales", shows: () => ["Instrument"] },
    { name: "Pinnwand", path: club("pinnwand"), shows: ({ run }) => [`Uniformen mitbringen ${run}`, "Am Freitag"] },
    { name: "Vereinsnachrichten", path: club("nachrichten"), shows: () => ["Nachrichten öffnen"] },
    { name: "Umfragen", path: club("umfragen"), shows: ({ run }) => [`Grillfest? ${run}`, "Umfrage beenden"] },
    { name: "Dateien", path: club("dateien"), shows: () => ["Datei hochladen"] },
    { name: "Vereinstermine", path: club("termine"), shows: ({ run }) => [`Generalprobe ${run}`, "Bitte pünktlich", "Einspielen", "Klarinetten: fehlt"] },
    { name: "Programm", path: club("programm"), shows: ({ run }) => [`Generalprobe ${run}`] },
    { name: "Abwesenheiten", path: club("abwesenheiten"), shows: () => ["Meine Abwesenheiten", "Urlaub"] },
    { name: "Statistik", path: club("statistik"), shows: () => ["Anwesenheit pro Mitglied"] },
    { name: "Notenarchiv", path: club("notenarchiv"), shows: ({ run }) => [`Florentiner Marsch ${run}`, "Julius Fučík"] },
    { name: "Mitglieder", path: club("mitglieder"), shows: () => ["test test", "Klarinetten"] },
    { name: "Rollen", path: club("rollen"), shows: () => ["Schatzmeister"] },
    { name: "Vereinsinventar", path: club("inventar"), shows: ({ run }) => [`Tuba ${run}`, "Miraphone"] },
    { name: "Vereinseinstellungen", path: club("bearbeiten"), shows: () => ["Hausnummer", "Gefahrenbereich"] },
];

/** Raw keys, unescaped entities, "undefined" and the like never belong on a page. */
const expectCleanText = async (page: Page) => {
    const text = await page.locator("main").first().innerText();
    expect(text).not.toMatch(/undefined|\[object|NaN|Invalid Date|&amp;|\{\{|\d{4}-\d{2}-\d{2}/);
    expect(text).not.toMatch(/\b(clubEvents|club|home|sheets|folderPage|messages|inventory)\.[a-z]\w+/);
};

/** Texts that stick out of their card on the right. */
const textOutsideOfCards = (page: Page) =>
    page.locator("main [data-slot=card]").evaluateAll((cards) =>
        cards.flatMap((card) => {
            const edge = card.getBoundingClientRect().right + 1;
            return [...card.querySelectorAll("p, span, h2, h3, a, button")]
                .filter((el) => el.getBoundingClientRect().right > edge && !el.closest("[class*=overflow-]"))
                .map((el) => el.textContent?.slice(0, 80));
        }),
    );

for (const { name, path, shows } of PAGES) {
    test(`${name}: shows the stored data on desktop and phone`, async ({ page, data }) => {
        await page.goto(`/ui${path(data)}`);
        for (const text of shows(data)) await expect(page.locator("main").getByText(text).locator("visible=true").first()).toBeVisible();
        await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
        await expectCleanText(page);

        expect(await textOutsideOfCards(page)).toEqual([]);

        await page.setViewportSize({ width: 375, height: 780 });
        expect(await textOutsideOfCards(page)).toEqual([]);
        const overflow = await page.evaluate(() =>
            Math.max(...[...document.querySelectorAll("main")].map((el) => el.scrollWidth - el.clientWidth)),
        );
        expect(overflow).toBeLessThanOrEqual(0);
    });
}

test("play mode opens the program", async ({ page, data }) => {
    await page.goto(`/ui/play/event/${data.club.id}/${data.rehearsal.id}`);
    await expect(page.getByRole("heading", { name: "Einspielen" })).toBeVisible();
});

test("the English version contains no German", async ({ page, data }) => {
    await page.addInitScript(() => localStorage.setItem("i18nextLng", "en"));
    for (const section of ["termine", "programm", "statistik", "umfragen", "abwesenheiten", "bearbeiten"]) {
        await page.goto(`/ui${club(section)(data)}`);
        await expect(page.getByRole("navigation", { name: "Club areas" })).toBeVisible();
        await expect(page.locator("main h1")).toBeVisible();
        await page.waitForTimeout(500);
        expect(await page.locator("main").innerText()).not.toMatch(/\b(Speichern|Löschen|Termin|Mitglied|Hinzufügen|Anwesenheit|Wähle|Titel)\b/);
    }
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
});
