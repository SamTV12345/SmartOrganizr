import type { UpcomingItem } from "@/src/utils/UpcomingEvents";

export type StaffEvent = UpcomingItem & {
    /** 0 = Monday … 6 = Sunday. */
    day: number;
    /** Staff position, higher is further up: section rehearsal, rehearsal, other, concert. */
    height: 0 | 1 | 2 | 3;
};

export type StaffWeek = { start: Date; events: StaffEvent[] };

const mondayOf = (date: Date) => {
    const monday = new Date(date.getFullYear(), date.getMonth(), date.getDate());
    monday.setDate(monday.getDate() - ((monday.getDay() + 6) % 7));
    return monday;
};

const heightOf = (event: UpcomingItem): StaffEvent["height"] => {
    if (event.eventType === "CONCERT") return 3;
    if (event.eventType !== "REHEARSAL") return 2;
    return event.sectionBound ? 0 : 1;
};

/** Groups events into consecutive weeks (one bar each), starting with the week of `from`. */
export const buildWeeks = (events: UpcomingItem[], from: Date, count: number): StaffWeek[] => {
    const first = mondayOf(from);
    return Array.from({ length: count }, (_, i) => {
        const start = new Date(first);
        start.setDate(first.getDate() + 7 * i);
        const end = new Date(start);
        end.setDate(start.getDate() + 7);
        return {
            start,
            events: events.flatMap((event) => {
                if (!event.startDate) return [];
                const at = new Date(event.startDate);
                if (at < start || at >= end) return [];
                return [{ ...event, day: (at.getDay() + 6) % 7, height: heightOf(event) }];
            }),
        };
    });
};
