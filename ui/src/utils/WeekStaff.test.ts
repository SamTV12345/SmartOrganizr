import { describe, expect, it } from "vitest";
import { initialsOf } from "./Initials";
import { buildWeeks } from "./WeekStaff";
import type { UpcomingItem } from "./UpcomingEvents";

const event = (id: string, at: Date, extra: Partial<UpcomingItem> = {}): UpcomingItem => ({
    id,
    summary: id,
    startDate: at.toISOString(),
    origin: "club",
    eventType: "REHEARSAL",
    ...extra,
});

describe("buildWeeks", () => {
    // Local dates on purpose: weeks follow the calendar of the viewer.
    const thursday = new Date(2026, 11, 31, 12);

    it("starts on Monday and covers whole weeks across the new year", () => {
        const weeks = buildWeeks([], thursday, 3);
        expect(weeks.map((w) => [w.start.getMonth(), w.start.getDate(), w.start.getDay()])).toEqual([
            [11, 28, 1],
            [0, 4, 1],
            [0, 11, 1],
        ]);
    });

    it("treats Sunday as the last day of the week", () => {
        const weeks = buildWeeks([event("concert", new Date(2027, 0, 3, 23, 30))], thursday, 2);
        expect(weeks[0].events.map((e) => e.day)).toEqual([6]);
        expect(weeks[1].events).toEqual([]);
        expect(buildWeeks([], new Date(2027, 0, 3), 1)[0].start.getDate()).toBe(28);
    });

    it("places events by kind", () => {
        const at = new Date(2027, 0, 1, 19);
        const [week] = buildWeeks(
            [
                event("section", at, { sectionBound: true }),
                event("rehearsal", at),
                event("feed", at, { origin: "feed", eventType: undefined }),
                event("concert", at, { eventType: "CONCERT" }),
            ],
            thursday,
            1,
        );
        expect(week.events.map((e) => e.height)).toEqual([0, 1, 2, 3]);
    });

    it("drops events without a date or outside the range", () => {
        const weeks = buildWeeks([event("far", new Date(2027, 5, 1)), { ...event("x", thursday), startDate: undefined }], thursday, 4);
        expect(weeks.flatMap((w) => w.events)).toEqual([]);
    });
});

describe("initialsOf", () => {
    it("uses at most two words", () => {
        expect(initialsOf("Musikverein Harmonie Bous")).toBe("MH");
        expect(initialsOf(" jugend ")).toBe("J");
        expect(initialsOf("")).toBe("");
    });
});
