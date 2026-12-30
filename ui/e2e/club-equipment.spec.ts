import { test, expect, baseClub, CLUB_ID, E2E_USER, type ApiMock } from "./fixtures";

// Club equipment (Vereinsinventar): managers keep the register and record loans,
// plain members only get their own loans. The backend is fully mocked.

const EQUIPMENT = `/v1/clubs/${CLUB_ID}/equipment`;

const tuba = {
    id: "eq-tuba",
    kind: "INSTRUMENT",
    name: "Tuba",
    manufacturer: "Miraphone 86",
    serialNumber: "4711",
    inventoryNumber: "I-1",
    conditionNote: "Delle am Schallbecher",
    nextMaintenance: "2020-03-01",
    retired: false,
};
const jacket = {
    id: "eq-jacket",
    kind: "UNIFORM",
    name: "Jacke",
    size: "52",
    inventoryNumber: "U-7",
    retired: false,
    currentLoan: { id: "loan-1", borrowerName: "Pat O'Neil", lentOn: "2020-01-10", dueOn: "2020-02-10" },
};
const stand = { id: "eq-stand", kind: "OTHER", name: "Notenpult", retired: true };

function clubMocks(api: ApiMock, role: "LEITER" | "MITGLIED") {
    const manager = role === "LEITER";
    api.json(`/v1/clubs/${E2E_USER.sub}`, [baseClub()]);
    api.json("/v1/notifications/unread-summary", { total: 0, clubs: [] });
    api.json(`/v1/clubs/${CLUB_ID}/me/permissions`, {
        role,
        can_manage_roles: manager,
        can_invite_members: manager,
        can_manage_events: manager,
        section_write: {},
    });
    api.json(`/v1/clubs/${CLUB_ID}/members`, [
        { user_id: "alice", username: "alice", firstname: "Alice", lastname: "Adler", role: "MITGLIED" },
    ]);
}

test("manager filters the list and lends an item", async ({ page, api }) => {
    clubMocks(api, "LEITER");
    api.json(EQUIPMENT, [jacket, tuba, stand], { method: "GET" });
    api.json(`${EQUIPMENT}/eq-tuba/loans`, [], { method: "GET" });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=inventar`);

    const items = page.getByTestId("equipment-item");
    await expect(items).toHaveCount(3, { timeout: 15_000 });
    // Names and dates come through unescaped.
    await expect(items.filter({ hasText: "Jacke" })).toContainText("Pat O'Neil, since 01/10/2020 · due back 02/10/2020");
    for (const [status, count] of Object.entries({ all: 3, available: 1, lent: 1, overdue: 1, maintenance: 1, retired: 1 })) {
        await expect(page.getByTestId(`equipment-status-${status}`)).toContainText(String(count));
    }

    await page.getByTestId("equipment-status-overdue").click();
    await expect(items).toHaveText(/Jacke/);
    await page.getByTestId("equipment-status-all").click();
    await page.getByRole("searchbox").fill("miraphone");
    await expect(items).toHaveText(/Tuba/);

    // A retired item offers no loan.
    await page.getByRole("searchbox").fill("notenpult");
    await expect(items).toHaveCount(1);
    await expect(items.getByRole("button", { name: "Lend" })).toHaveCount(0);
    await page.getByRole("searchbox").fill("tuba");

    await items.getByRole("button", { name: "Lend" }).click();
    const dialog = page.getByRole("dialog");
    const submit = dialog.getByRole("button", { name: "Lend" });
    await expect(submit).toBeDisabled();
    await dialog.getByLabel("Borrowed by").click();
    await page.getByRole("option", { name: "Alice Adler" }).click();
    await dialog.getByLabel("Lent on").fill("2020-05-02");
    await dialog.getByLabel("Planned return").fill("2020-05-01");
    await expect(submit).toBeDisabled();
    await dialog.getByLabel("Planned return").fill("");

    // Someone else was faster: the conflict is explained, the dialog stays open.
    await page.route(`**${EQUIPMENT}/eq-tuba/loans`, (route) =>
        route.request().method() === "POST" ? route.fulfill({ status: 409, body: "equipment is on loan" }) : route.fallback(),
    );
    await submit.click();
    await expect(dialog.getByRole("alert")).toHaveText("The item is currently on loan.");
    await page.unroute(`**${EQUIPMENT}/eq-tuba/loans`);

    const lent = { ...tuba, currentLoan: { id: "loan-2", borrowerName: "Alice Adler", lentOn: "2020-05-02" } };
    api.json(EQUIPMENT, [jacket, lent, stand], { method: "GET" });
    api.json(`${EQUIPMENT}/eq-tuba/loans`, lent, { method: "POST" });
    const request = page.waitForRequest((r) => r.method() === "POST" && r.url().endsWith("/eq-tuba/loans"));
    await submit.click();
    expect((await request).postDataJSON()).toEqual({ userId: "alice", lentOn: "2020-05-02", dueOn: "", note: "" });
    await expect(dialog).toHaveCount(0);
    await expect(items).toContainText("Alice Adler, since 05/02/2020");
});

test("manager adds an item, records a return and sees the history", async ({ page, api }) => {
    clubMocks(api, "LEITER");
    api.json(EQUIPMENT, [], { method: "GET" });
    await page.goto(`/ui/clubs/${CLUB_ID}?section=inventar`);
    await expect(page.getByText("Nothing recorded yet.")).toBeVisible({ timeout: 15_000 });

    await page.getByRole("button", { name: "Add item" }).click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByLabel("Size")).toHaveCount(0);
    await dialog.getByLabel("Type").click();
    await page.getByRole("option", { name: "Uniform" }).click();
    await dialog.getByLabel("Name", { exact: true }).fill("Jacke");
    await dialog.getByLabel("Size").fill("52");
    await dialog.getByLabel("Inventory number").fill("U-7");
    api.json(EQUIPMENT, jacket, { method: "POST" });
    api.json(EQUIPMENT, [jacket], { method: "GET" });
    const created = page.waitForRequest((r) => r.method() === "POST" && r.url().endsWith("/equipment"));
    await dialog.getByRole("button", { name: "Save" }).click();
    expect((await created).postDataJSON()).toMatchObject({ kind: "UNIFORM", name: "Jacke", size: "52", inventoryNumber: "U-7" });

    const item = page.getByTestId("equipment-item");
    await item.getByRole("button", { name: "Take back" }).click();
    const submit = dialog.getByRole("button", { name: "Take back" });
    await dialog.getByLabel("Returned on").fill("2020-01-09"); // before it was lent
    await expect(submit).toBeDisabled();
    await dialog.getByLabel("Returned on").fill("2020-01-20");
    const back = { ...jacket, currentLoan: undefined };
    api.json(EQUIPMENT, [back], { method: "GET" });
    api.json(`${EQUIPMENT}/eq-jacket/loans/loan-1/return`, back, { method: "POST" });
    api.json(`${EQUIPMENT}/eq-jacket/loans`, [{ ...jacket.currentLoan, returnedOn: "2020-01-20" }], { method: "GET" });
    await submit.click();
    await expect(item).toContainText("Available");

    await item.getByRole("button", { name: /Jacke/ }).click();
    await expect(page.getByTestId("equipment-history")).toContainText("01/10/2020 – 01/20/2020");
    await expect(page.getByTestId("equipment-history")).toContainText("Pat O'Neil");
});

test("a plain member only gets their own loans", async ({ page, api }) => {
    clubMocks(api, "MITGLIED");
    const listRequests: string[] = [];
    page.on("request", (r) => r.url().endsWith("/equipment") && listRequests.push(r.url()));
    api.json(`${EQUIPMENT}/mine`, [
        { id: "loan-1", kind: "UNIFORM", name: "Jacke", size: "52", lentOn: "2020-01-10", dueOn: "2020-02-10" },
        { id: "loan-0", kind: "INSTRUMENT", name: "Horn", lentOn: "2019-01-10", returnedOn: "2019-02-10" },
    ]);
    await page.goto(`/ui/clubs/${CLUB_ID}?section=inventar`);

    const loans = page.getByTestId("my-equipment-loan");
    await expect(loans).toHaveCount(2, { timeout: 15_000 });
    await expect(loans.first()).toContainText("Overdue");
    await expect(loans.last()).toContainText("01/10/2019 – 02/10/2019");
    await expect(page.getByRole("button", { name: "Add item" })).toHaveCount(0);
    await expect(page.getByTestId("equipment-status-all")).toHaveCount(0);
    expect(listRequests).toEqual([]);
});
