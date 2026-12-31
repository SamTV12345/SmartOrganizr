import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { $api } from "@/src/api/client";
import { ClubEventResponseControls } from "@/src/components/ClubEventResponseControls";
import { useDateFormat } from "@/src/hooks/useDateFormat";
import type { ClubEventModel } from "@/src/models/ClubEvent";
import { formatBars } from "@/src/utils/RehearsalPrep";
import type { UpcomingItem } from "@/src/utils/UpcomingEvents";

type NextEventProps = {
    next: UpcomingItem;
    /** Set when the next event is a club event, which can be answered here. */
    clubEvent?: ClubEventModel;
};

export const NextEvent = ({ next, clubEvent }: NextEventProps) => {
    const { t } = useTranslation();
    const { formatDateParts, formatTimeRange } = useDateFormat();
    const date = formatDateParts(next.startDate);

    return (
        <section
            aria-label={t("home.next")}
            className="bg-hero flex flex-wrap overflow-hidden rounded-2xl text-white"
            data-testid="next-event"
        >
            <div className="bg-brass text-brass-foreground flex w-26 shrink-0 flex-col justify-center p-4 font-semibold sm:w-44 sm:p-7">
                <span className="text-sm sm:text-base">{date.weekday}</span>
                <span className="font-heading text-6xl leading-none font-extrabold tracking-tighter sm:text-8xl">{date.day}</span>
                <span className="text-sm sm:mt-1 sm:text-base">
                    {date.month} {date.year}
                </span>
            </div>
            <div className="flex min-w-0 flex-1 flex-col justify-center p-4 sm:min-w-80 sm:justify-between sm:gap-6 sm:p-7">
                <div>
                    <h2 className="text-2xl leading-tight font-bold break-words sm:text-3xl">{next.summary}</h2>
                    <p className="text-hero-muted mt-1.5">
                        {[formatTimeRange(next.startDate, clubEvent?.endDate), next.location, next.origin === "feed" ? t("dashboard.originFeed") : next.clubName].filter(Boolean).join(", ")}
                    </p>
                </div>
                {clubEvent && (
                    <div className="hidden sm:block">
                        <ClubEventResponseControls key={clubEvent.id} event={clubEvent} tone="hero" />
                    </div>
                )}
            </div>
            {clubEvent && (
                <div className="w-full px-4 pt-4 pb-4 sm:hidden">
                    <ClubEventResponseControls key={clubEvent.id} event={clubEvent} tone="hero" />
                </div>
            )}
            {clubEvent && <Practice event={clubEvent} />}
        </section>
    );
};

const Practice = ({ event }: { event: ClubEventModel }) => {
    const { t } = useTranslation();
    const { data } = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/rehearsal-hints", {
        params: { path: { clubId: event.clubId, eventId: event.id } },
    });
    const hints = (data ?? []).filter((hint) => hint.forMe && !hint.practiced).slice(0, 3);

    return (
        <div className="bg-hero-deep flex w-full flex-col justify-between gap-3 p-4 sm:p-7 lg:w-72">
            <div>
                <h3 className="font-sans font-semibold tracking-normal">{t("home.practice")}</h3>
                {hints.length === 0 ? (
                    <p className="text-hero-muted mt-1 text-sm">{t("home.noPractice")}</p>
                ) : (
                    <ul className="mt-2 space-y-2.5 text-[15px]">
                        {hints.map((hint) => {
                            const bars = formatBars(hint.barFrom, hint.barTo);
                            return (
                                <li key={hint.id}>
                                    <span className="block font-semibold">{hint.title}</span>
                                    <span className="text-hero-muted line-clamp-2">
                                        {[bars && t("home.bars", { bars }), hint.text].filter(Boolean).join(", ")}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </div>
            <Link
                to={`/play/event/${event.clubId}/${event.id}`}
                className="text-brass-soft inline-flex min-h-11 items-center self-start font-semibold underline underline-offset-4"
            >
                {t("home.openSheets")}
            </Link>
        </div>
    );
};
