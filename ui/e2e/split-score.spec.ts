import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";
import type { Page } from "@playwright/test";
import { collection } from "./collectionPdf";

// One PDF with all parts of a piece: the parts are found by their headings, corrected and uploaded.

const SCORE_ID = "score-1";
const sections = [
    { id: "sec-fl", name: "Flöten", memberCount: 2 },
    { id: "sec-kl", name: "Klarinetten", memberCount: 3 },
    { id: "sec-hr", name: "Hörner", memberCount: 2 },
];

type Uploaded = { name: string; sectionId: string | null; pages: number };

const mockArchive = async (page: Page, api: ApiMock) => {
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, { role: "LEITER", can_manage_roles: true, can_invite_members: true, can_manage_events: true, section_write: {} });
    api.json(`/v1/clubs/${CLUB_ID}/members`, []);
    api.json(`/v1/clubs/${CLUB_ID}/sections`, sections);
    const score = { id: SCORE_ID, title: "Trumpet Voluntary", partCount: 0, parts: [] as object[] };
    const uploaded: Uploaded[] = [];
    await page.route(`**/api/v1/clubs/${CLUB_ID}/scores**`, async (route) => {
        const request = route.request();
        const url = new URL(request.url());
        if (request.method() !== "POST") return route.fulfill({ json: url.pathname.endsWith("/scores") ? [score] : score });
        const body = request.postDataBuffer()!.toString("latin1");
        const field = (name: string) => new RegExp(`name="${name}"\\r\\n\\r\\n([^\\r]*)`).exec(body)?.[1] ?? null;
        const name = Buffer.from(field("name")!, "latin1").toString("utf8");
        expect(body).toContain("%PDF-");
        uploaded.push({ name, sectionId: field("sectionId"), pages: Number(/\/Count (\d+)/.exec(body)?.[1]) });
        score.parts.push({ id: `p${uploaded.length}`, name, sizeBytes: 1000 });
        score.partCount = uploaded.length;
        return route.fulfill({ json: score });
    });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=notenarchiv`);
    await page.getByTestId("score-item").getByRole("button").first().click();
    return uploaded;
};

const parts = (page: Page) =>
    page.getByTestId("split-part").evaluateAll((cards) =>
        cards.map((card) => `${card.querySelector("input")!.value} | ${card.querySelector("select")!.selectedOptions[0].text} | ${card.querySelector("p")!.textContent}`),
    );

const SUGGESTED = [
    "Flute | Flöten | Seite 1",
    "1st Clarinet in Bb | Klarinetten | Seiten 3–4",
    "2. Klarinette in B | Klarinetten | Seiten 5–6",
    "Horn in F | Hörner | Seite 7",
];

test.use({ locale: "de-DE" });

for (const scanned of [false, true]) {
    test(`finds the parts of a ${scanned ? "scanned" : "digital"} PDF`, async ({ page, api, browser }) => {
        test.setTimeout(120_000);
        const uploaded = await mockArchive(page, api);
        const outside: string[] = [];
        page.on("request", (request) => {
            if (/^https?:/.test(request.url()) && !["localhost", "127.0.0.1"].includes(new URL(request.url()).hostname)) outside.push(request.url());
        });
        await page.getByLabel("Sammel-PDF aufteilen").setInputFiles({ name: "Satz.pdf", mimeType: "application/pdf", buffer: await collection(browser, scanned) });
        await expect(page.getByTestId("split-part")).toHaveCount(4, { timeout: 90_000 });
        expect(await parts(page)).toEqual(SUGGESTED);
        await expect(page.getByRole("region", { name: "Weggelassen" }).getByText("Seite 2")).toBeVisible();

        await page.getByRole("button", { name: "4 Stimmen hochladen" }).click();
        await expect(page.getByTestId("score-part")).toHaveCount(4);
        expect(uploaded).toEqual([
            { name: "Flute", sectionId: "sec-fl", pages: 1 },
            { name: "1st Clarinet in Bb", sectionId: "sec-kl", pages: 2 },
            { name: "2. Klarinette in B", sectionId: "sec-kl", pages: 2 },
            { name: "Horn in F", sectionId: "sec-hr", pages: 1 },
        ]);
        // Everything, the text recognition included, comes from our own server.
        expect(outside).toEqual([]);
    });
}

test("the suggestion can be changed, also on a phone", async ({ page, api, browser }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    const uploaded = await mockArchive(page, api);
    await page.getByLabel("Sammel-PDF aufteilen").setInputFiles({ name: "Satz.pdf", mimeType: "application/pdf", buffer: await collection(browser, false) });
    await expect(page.getByTestId("split-part")).toHaveCount(4, { timeout: 30_000 });

    // Nothing sticks out of the dialog.
    const dialog = page.getByRole("dialog");
    expect(await dialog.evaluate((d) => [d, ...d.querySelectorAll("*")].every((e) => e.getBoundingClientRect().right <= d.getBoundingClientRect().right + 1))).toBe(true);

    // Page 6 is a part of its own and needs a name before the upload.
    await page.getByRole("button", { name: "Ab Seite 6 neue Stimme" }).click();
    const upload = page.getByRole("button", { name: /hochladen$/ }).last();
    await expect(upload).toBeDisabled();
    const added = page.getByRole("region", { name: "Wie heißt diese Stimme?" });
    await added.getByRole("textbox").fill("3. Klarinette");
    await added.or(page.getByRole("region", { name: "3. Klarinette" })).getByRole("textbox").blur();
    await expect(page.getByRole("region", { name: "3. Klarinette" }).getByRole("combobox")).toHaveValue("sec-kl");

    await page.getByRole("button", { name: "Seite 7 weglassen" }).click();
    await page.getByRole("button", { name: "Seite 3 zur vorigen Stimme" }).click();
    expect(await parts(page)).toEqual(["Flute | Flöten | Seiten 1, 3–4", "2. Klarinette in B | Klarinetten | Seite 5", "3. Klarinette | Klarinetten | Seite 6"]);

    await page.getByRole("button", { name: "Seite 5 groß zeigen" }).click();
    await expect(page.getByRole("img", { name: "Seite 5" })).toBeVisible();
    await page.getByRole("button", { name: "Zurück" }).click();
    await upload.click();
    await expect.poll(() => uploaded.map((u) => [u.name, u.pages])).toEqual([["Flute", 3], ["2. Klarinette in B", 1], ["3. Klarinette", 1]]);
});

test("a broken PDF is told", async ({ page, api }) => {
    await mockArchive(page, api);
    await page.getByLabel("Sammel-PDF aufteilen").setInputFiles({ name: "x.pdf", mimeType: "application/pdf", buffer: Buffer.from("no pdf") });
    await expect(page.getByRole("alert")).toContainText("konnte nicht gelesen werden");
});
