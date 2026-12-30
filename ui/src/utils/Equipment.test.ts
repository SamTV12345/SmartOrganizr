import { describe, expect, it } from "vitest";
import type { ClubEquipment } from "@/src/api/types";
import { countByStatus, equipmentErrorKey, filterEquipment, isOverdue, type EquipmentFilter } from "./Equipment";

const TODAY = "2026-05-10";
const items: ClubEquipment[] = [
    { id: "free", kind: "INSTRUMENT", name: "Tuba", manufacturer: "Miraphone 86", inventoryNumber: "I-1", nextMaintenance: TODAY },
    { id: "lent", kind: "INSTRUMENT", name: "Horn", currentLoan: { borrowerName: "Anna Beispiel", lentOn: "2026-05-01", dueOn: TODAY } },
    { id: "late", kind: "UNIFORM", name: "Jacke", size: "52", currentLoan: { borrowerName: "Bernd", lentOn: "2026-01-01", dueOn: "2026-05-09" } },
    { id: "gone", kind: "OTHER", name: "Pult", retired: true, nextMaintenance: "2020-01-01" },
];
const ids = (filter: Partial<EquipmentFilter>) =>
    filterEquipment(items, { search: "", kind: "all", status: "all", ...filter }, TODAY).map((item) => item.id);

describe("equipment status", () => {
    it("is overdue only after the due day and while not returned", () => {
        expect(isOverdue({ dueOn: TODAY }, TODAY)).toBe(false);
        expect(isOverdue({ dueOn: "2026-05-09" }, TODAY)).toBe(true);
        expect(isOverdue({ dueOn: "2026-05-09", returnedOn: "2026-05-12" }, TODAY)).toBe(false);
        expect(isOverdue({}, TODAY)).toBe(false);
    });

    it("counts overlapping states and leaves retired items out of the others", () => {
        expect(countByStatus(items, TODAY)).toEqual({ all: 4, available: 1, lent: 2, overdue: 1, maintenance: 1, retired: 1 });
    });
});

describe("filterEquipment", () => {
    it("combines kind and status", () => {
        expect(ids({ kind: "INSTRUMENT" })).toEqual(["free", "lent"]);
        expect(ids({ kind: "INSTRUMENT", status: "lent" })).toEqual(["lent"]);
        expect(ids({ kind: "INSTRUMENT", status: "overdue" })).toEqual([]);
    });

    it("searches all words across item and borrower", () => {
        expect(ids({ search: " miraphone TUBA " })).toEqual(["free"]);
        expect(ids({ search: "i-1" })).toEqual(["free"]);
        expect(ids({ search: "anna" })).toEqual(["lent"]);
        expect(ids({ search: "tuba anna" })).toEqual([]);
    });
});

describe("equipmentErrorKey", () => {
    it("falls back to the generic message", () => {
        expect(equipmentErrorKey("equipment is on loan")).toBe("equipment.error.onLoan");
        expect(equipmentErrorKey("boom")).toBe("equipment.error.generic");
        expect(equipmentErrorKey(new TypeError("Failed to fetch"))).toBe("equipment.error.generic");
    });
});
