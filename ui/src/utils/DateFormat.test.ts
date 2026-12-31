import { describe, expect, it } from "vitest";
import { formatDateCompact, formatDateLong, formatDateOnly, formatDateParts, formatDateTime, formatTimeRange, resolveDateLocale } from "@/src/utils/DateFormat";

describe("resolveDateLocale", () => {
    it("picks German for de and its regional variants", () => {
        expect(resolveDateLocale("de").code).toBe("de");
        expect(resolveDateLocale("de-AT").code).toBe("de");
    });

    it("falls back to US English for everything else", () => {
        expect(resolveDateLocale("en").code).toBe("en-US");
        expect(resolveDateLocale("fr").code).toBe("en-US");
        expect(resolveDateLocale("").code).toBe("en-US");
    });
});

describe("formatDateTime", () => {
    it("formats German and English differently", () => {
        const iso = "2026-03-04T15:30:00.000Z";
        const german = formatDateTime(iso, "de");
        const english = formatDateTime(iso, "en");
        expect(german).not.toBe("");
        expect(english).not.toBe("");
        expect(german).not.toBe(english);
    });

    it("returns an empty string for missing or invalid input", () => {
        expect(formatDateTime(undefined, "de")).toBe("");
        expect(formatDateTime(null, "de")).toBe("");
        expect(formatDateTime("", "de")).toBe("");
        expect(formatDateTime("not-a-date", "de")).toBe("");
        expect(formatDateTime(Number.NaN, "de")).toBe("");
    });

    it("accepts epoch milliseconds and Date objects, not just ISO strings", () => {
        const iso = "2026-03-04T15:30:00.000Z";
        const epoch = new Date(iso).getTime();
        expect(formatDateTime(epoch, "de")).toBe(formatDateTime(iso, "de"));
        expect(formatDateTime(new Date(iso), "de")).toBe(formatDateTime(iso, "de"));
    });
});

describe("formatDateLong", () => {
    it("spells the month out in the active language", () => {
        const iso = "2026-03-04T12:00:00.000Z";
        expect(formatDateLong(iso, "de")).toContain("März");
        expect(formatDateLong(iso, "en")).toContain("March");
    });

    it("returns an empty string for invalid input", () => {
        expect(formatDateLong("nope", "de")).toBe("");
    });
});

describe("formatDateOnly", () => {
    it("omits the time", () => {
        const formatted = formatDateOnly("2026-03-04T15:30:00.000Z", "de");
        expect(formatted).not.toBe("");
        expect(formatted).not.toContain(":");
    });

    it("returns an empty string for invalid input", () => {
        expect(formatDateOnly("nope", "en")).toBe("");
    });
});

describe("dates in lists", () => {
    const now = new Date(2026, 11, 31);
    const at = (year: number, month: number, day: number, hour: number) => new Date(year, month - 1, day, hour, 30);

    it("names the year only when it is not the current one", () => {
        expect(formatDateCompact(at(2026, 12, 31, 19), "de", now)).toBe("Do 31. Dezember, 19:30");
        expect(formatDateCompact(at(2028, 2, 4, 19), "de", now)).toBe("Fr 4. Februar 2028, 19:30");
        expect(formatDateParts(at(2026, 12, 31, 19), "de", now).year).toBe("");
        expect(formatDateParts(at(2027, 1, 2, 19), "de", now).year).toBe("2027");
    });

    it("shows the end date of an event that ends on another day", () => {
        expect(formatTimeRange(at(2027, 1, 2, 19), at(2027, 1, 2, 21), "de", now)).toBe("19:30 – 21:30");
        expect(formatTimeRange(at(2027, 1, 12, 9), at(2027, 1, 14, 16), "de", now)).toBe("09:30 – Do 14. Januar 2027, 16:30");
        expect(formatTimeRange(at(2027, 1, 2, 19), "", "de", now)).toBe("19:30");
        expect(formatTimeRange(undefined, undefined, "de", now)).toBe("");
    });
});
