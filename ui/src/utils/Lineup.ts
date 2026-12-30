import type { EventLineup, LineupMember, LineupSection } from "@/src/api/types";

/** Sections that miss their minimum, the unreachable ones first. */
export const lineupIssues = (sections: LineupSection[]): LineupSection[] => [
    ...sections.filter((section) => section.status === "MISSING"),
    ...sections.filter((section) => section.status === "UNSURE"),
];

/** Without a minimum in any section there is nothing to check. */
export const hasLineupCheck = (lineup: EventLineup): boolean => lineup.sections.some((section) => !!section.status);

export const LINEUP_ANSWERS = ["YES", "MAYBE", "OPEN", "NO", "ABSENT"] as const;

/** Members by answer in a fixed order; empty groups are dropped. */
export const groupByAnswer = (members: LineupMember[]) =>
    LINEUP_ANSWERS.map((answer) => ({
        answer,
        names: members.filter((member) => member.answer === answer).map((member) => member.displayName),
    })).filter((group) => group.names.length > 0);

/** "" clears the minimum (null); undefined marks invalid input. */
export const parseMinLineup = (raw: string): number | null | undefined => {
    const value = raw.trim();
    if (value === "") return null;
    if (!/^\d{1,3}$/.test(value) || Number(value) < 1) return undefined;
    return Number(value);
};
