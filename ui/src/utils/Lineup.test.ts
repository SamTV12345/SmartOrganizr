import { describe, expect, it } from "vitest";
import type { LineupSection } from "@/src/api/types";
import { groupByAnswer, hasLineupCheck, lineupIssues, parseMinLineup } from "@/src/utils/Lineup";

const section = (sectionName: string, status?: LineupSection["status"]): LineupSection => ({
    sectionId: sectionName,
    sectionName,
    yesCount: 0,
    maybeCount: 0,
    openCount: 0,
    noCount: 0,
    status,
});

describe("lineupIssues", () => {
    it("lists missing sections before unsure ones and skips the rest", () => {
        const issues = lineupIssues([section("Flöte", "OK"), section("Horn", "UNSURE"), section("Pauke"), section("Tuba", "MISSING")]);
        expect(issues.map((s) => s.sectionName)).toEqual(["Tuba", "Horn"]);
    });
});

describe("hasLineupCheck", () => {
    it("needs at least one section with a minimum", () => {
        const lineup = { eventId: "e", unassignedCount: 0, namesHidden: false };
        expect(hasLineupCheck({ ...lineup, sections: [] })).toBe(false);
        expect(hasLineupCheck({ ...lineup, sections: [section("Pauke")] })).toBe(false);
        expect(hasLineupCheck({ ...lineup, sections: [section("Pauke"), section("Tuba", "OK")] })).toBe(true);
    });
});

describe("groupByAnswer", () => {
    it("keeps a fixed order and drops empty groups", () => {
        expect(
            groupByAnswer([
                { userId: "1", displayName: "A", answer: "ABSENT" },
                { userId: "2", displayName: "B", answer: "YES" },
                { userId: "3", displayName: "C", answer: "YES" },
            ]),
        ).toEqual([
            { answer: "YES", names: ["B", "C"] },
            { answer: "ABSENT", names: ["A"] },
        ]);
    });
});

describe("parseMinLineup", () => {
    it("treats empty as off and rejects invalid input", () => {
        expect(parseMinLineup(" ")).toBeNull();
        expect(parseMinLineup("3")).toBe(3);
        for (const raw of ["0", "-1", "1.5", "1000", "x"]) expect(parseMinLineup(raw)).toBeUndefined();
    });
});
