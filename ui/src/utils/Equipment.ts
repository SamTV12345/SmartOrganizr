import type { ClubEquipment, ClubEquipmentKind } from "@/src/api/types";

export const EQUIPMENT_KINDS: ClubEquipmentKind[] = ["INSTRUMENT", "UNIFORM", "OTHER"];

// "all" plus the states an item can be in. They overlap: an item on loan can be
// overdue and due for maintenance at the same time.
export const EQUIPMENT_STATUSES = ["all", "available", "lent", "overdue", "maintenance", "retired"] as const;
export type EquipmentStatus = (typeof EQUIPMENT_STATUSES)[number];

type LoanDates = { dueOn?: string; returnedOn?: string };

/** `today` is the local calendar day as YYYY-MM-DD, which compares as text. */
export const isOverdue = (loan: LoanDates, today: string): boolean =>
    !loan.returnedOn && !!loan.dueOn && loan.dueOn < today;

export const hasStatus = (item: ClubEquipment, status: EquipmentStatus, today: string): boolean => {
    switch (status) {
        case "all":
            return true;
        case "available":
            return !item.retired && !item.currentLoan;
        case "lent":
            return !!item.currentLoan;
        case "overdue":
            return !!item.currentLoan && isOverdue(item.currentLoan, today);
        case "maintenance":
            return !item.retired && !!item.nextMaintenance && item.nextMaintenance <= today;
        case "retired":
            return !!item.retired;
    }
};

export const countByStatus = (items: ClubEquipment[], today: string): Record<EquipmentStatus, number> =>
    Object.fromEntries(
        EQUIPMENT_STATUSES.map((status) => [status, items.filter((item) => hasStatus(item, status, today)).length]),
    ) as Record<EquipmentStatus, number>;

export type EquipmentFilter = { search: string; kind: ClubEquipmentKind | "all"; status: EquipmentStatus };

export const filterEquipment = (items: ClubEquipment[], filter: EquipmentFilter, today: string): ClubEquipment[] => {
    const words = filter.search.toLowerCase().split(/\s+/).filter(Boolean);
    return items.filter((item) => {
        if (filter.kind !== "all" && item.kind !== filter.kind) return false;
        if (!hasStatus(item, filter.status, today)) return false;
        const haystack = [
            item.name,
            item.manufacturer,
            item.serialNumber,
            item.inventoryNumber,
            item.size,
            item.currentLoan?.borrowerName,
        ]
            .filter(Boolean)
            .join(" ")
            .toLowerCase();
        return words.every((word) => haystack.includes(word));
    });
};

// The backend answers conflicts with 409 and one of these plain texts.
const ERROR_KEYS: Record<string, string> = {
    "inventory number already in use": "equipment.error.numberTaken",
    "equipment is on loan": "equipment.error.onLoan",
    "equipment is retired": "equipment.error.retired",
    "loan already returned": "equipment.error.alreadyReturned",
};

export const equipmentErrorKey = (error: unknown): string =>
    (typeof error === "string" ? ERROR_KEYS[error] : undefined) ?? "equipment.error.generic";
