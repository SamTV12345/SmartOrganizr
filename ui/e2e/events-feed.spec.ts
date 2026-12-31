import { test, expect, E2E_USER } from "./fixtures";

// Events as Konzertmeister delivers them: a long address in the description, often no place.
const event = (id: number, summary: string, extra = {}) => ({
    uid: `km-${id}`, summary, status: 0, url: "",
    description: `Probe\nhttps://web.konzertmeister.app/appointment/${id}`,
    startDate: "2099-01-07T18:30:00Z", endDate: "2099-01-07T20:30:00Z", ...extra,
});

test("calendar events stay inside their cards", async ({ page, api }) => {
    api.json(`/v1/events/${E2E_USER.sub}`, [
        event(4235991, "Probe OVW (ORCHESTERVEREIN WADGASSEN)"),
        event(4510709, "Generalprobe (ORCHESTERVEREIN WADGASSEN)", { location: "Weberstraße 39, 66787 Wadgassen-Hostenbach, Deutschland", status: 3 }),
        event(3627406, "Donaudampfschifffahrtsgesellschaftskapellenjubiläumsfestkonzert", { status: 1 }),
    ]);
    await page.goto("/ui/myDates");
    const cards = page.locator("[data-slot=card]");
    await expect(cards).toHaveCount(3);
    await expect(page.getByText("konzertmeister.app")).toHaveCount(0);

    for (const width of [1600, 1175, 820, 360]) {
        await page.setViewportSize({ width, height: 900 });
        const outside = await cards.evaluateAll((all) =>
            all.flatMap((card) => {
                const edge = card.getBoundingClientRect().right;
                return [...card.querySelectorAll("*")].filter((el) => el.getBoundingClientRect().right > edge).map((el) => `${el.tagName} ${el.textContent}`);
            }),
        );
        expect(outside, `at ${width}px`).toEqual([]);
    }

    await page.setViewportSize({ width: 1175, height: 928 });
    // The address is not lost, it is the button in the details.
    await cards.first().click();
    await expect(page.getByRole("dialog").locator('a[href="https://web.konzertmeister.app/appointment/4235991"]')).toBeVisible();
});
