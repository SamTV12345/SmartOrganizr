import { useMemo } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useDateFormat } from "@/src/hooks/useDateFormat";
import type { UpcomingItem } from "@/src/utils/UpcomingEvents";
import { buildWeeks, type StaffEvent } from "@/src/utils/WeekStaff";

const LINE_GAP = 14;

const Note = ({ event }: { event: StaffEvent }) => (
    <svg
        width="30"
        height="58"
        viewBox="0 0 30 58"
        aria-hidden="true"
        className="text-foreground absolute"
        style={{ left: `${4 + event.day * 13}%`, top: 8 - event.height * (LINE_GAP / 2) }}
    >
        <path d="M23 46V6" stroke="currentColor" strokeWidth="2" />
        <ellipse
            cx="14.5"
            cy="48"
            rx="9"
            ry="6.6"
            transform="rotate(-20 14.5 48)"
            fill={event.eventType === "CONCERT" ? "var(--brass)" : "currentColor"}
            stroke="currentColor"
            strokeWidth={event.eventType === "CONCERT" ? 2 : 0}
        />
    </svg>
);

/** The coming weeks as a staff: one bar per week, one note per event, concerts in brass. */
export const WeekStaff = ({ events }: { events: UpcomingItem[] }) => {
    const { t } = useTranslation();
    const { formatDateCompact } = useDateFormat();
    const weeks = useMemo(() => buildWeeks(events, new Date(), 4), [events]);

    return (
        <section aria-labelledby="home-weeks" className="space-y-3">
            <div className="flex items-baseline justify-between gap-4">
                <h2 id="home-weeks" className="text-xl font-bold">
                    {t("home.weeks")}
                </h2>
                <Link to="/myDates" className="text-accentDark shrink-0 font-semibold underline underline-offset-4">
                    {t("home.allDates")}
                </Link>
            </div>
            {/* Scrolls sideways on phones; focusable so it also works from the keyboard. */}
            <div className="snap-x overflow-x-auto pb-1" tabIndex={0} role="group" aria-labelledby="home-weeks">
                <ol className="border-foreground grid auto-cols-[72%] grid-flow-col border-l-2 sm:auto-cols-[42%] lg:auto-cols-fr">
                    {weeks.map((week) => (
                        <li key={week.start.toISOString()} className="border-foreground min-w-0 snap-start border-r-2">
                            <div
                                aria-hidden="true"
                                className="relative my-6"
                                style={{
                                    height: 4 * LINE_GAP + 1,
                                    backgroundImage: "linear-gradient(var(--staff) 1px, transparent 1px)",
                                    backgroundSize: `100% ${LINE_GAP}px`,
                                }}
                            >
                                {week.events.map((event) => (
                                    <Note key={`${event.origin}-${event.id}`} event={event} />
                                ))}
                            </div>
                            <ul className="space-y-2.5 px-3.5 pb-2">
                                {week.events.map((event) => (
                                    <li key={`${event.origin}-${event.id}`}>
                                        <Link
                                            to={event.clubId ? `/clubs/${event.clubId}?section=termine&event=${event.id}` : "/myDates"}
                                            className="block hover:underline"
                                        >
                                            <span className="block font-semibold break-words">{event.summary}</span>
                                            <span className="text-muted-foreground block text-sm">
                                                {formatDateCompact(event.startDate)}
                                            </span>
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </li>
                    ))}
                </ol>
            </div>
        </section>
    );
};
