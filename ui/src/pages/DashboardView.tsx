import { FC, FormEvent, ReactNode, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Search } from "lucide-react";
import { $api, http as axios } from "@/src/api/client";
import { apiURL } from "@/src/Keycloak";
import { useKeycloak } from "@/src/Keycloak/useKeycloak";
import { ClubEventResponseControls } from "@/src/components/ClubEventResponseControls";
import { NextEvent } from "@/src/components/home/NextEvent";
import { WeekStaff } from "@/src/components/home/WeekStaff";
import { OfflineSetlistsCard } from "@/src/components/player/OfflineSetlistsCard";
import { useDateFormat } from "@/src/hooks/useDateFormat";
import type { ClubEventModel } from "@/src/models/ClubEvent";
import type { EventModel } from "@/src/models/EventModel";
import type { PinboardPost } from "@/src/models/Pinboard";
import { useUnreadSummary } from "@/src/notifications/useUnreadSummary";
import { setNotesSearchText } from "@/src/store/CommonSlice";
import { useAppDispatch } from "@/src/store/hooks";
import { mergeUpcoming } from "@/src/utils/UpcomingEvents";

const MAX_OPEN = 5;

const useHomeEvents = () => {
    const user = useKeycloak();
    // Stable for the component lifetime: recomputing on each render would change the
    // query key every render and trigger an infinite refetch loop.
    const [since] = useState(() => new Date().toISOString());
    const { data: feedData, isLoading: feedLoading } = $api.useQuery("get", "/v1/events/{userId}", {
        params: { path: { userId: user.subject ?? "" }, query: { since } },
    });
    const { data: clubData, isLoading: clubLoading } = $api.useQuery("get", "/v1/club-events", {
        params: { query: { since } },
    });
    const clubEvents = (clubData as ClubEventModel[] | undefined) ?? [];
    return {
        events: mergeUpcoming(feedData as EventModel[] | undefined, clubEvents, Infinity),
        clubEvents,
        loading: feedLoading || clubLoading,
    };
};

export const DashboardView: FC = () => {
    const { t } = useTranslation();
    const { events, clubEvents, loading } = useHomeEvents();
    const next = events[0];
    const nextClubEvent = clubEvents.find((event) => next?.origin === "club" && event.id === next.id);
    const unanswered = clubEvents.filter((event) => !event.cancelled && !event.myStatus);
    // The next event is answered in the panel above the list.
    const open = unanswered.filter((event) => event.id !== nextClubEvent?.id).slice(0, MAX_OPEN);

    return (
        <div className="mx-auto w-full max-w-6xl space-y-8 px-4 py-6 md:px-8 md:py-9">
            <header className="flex flex-wrap items-end justify-between gap-4">
                <Greeting openAnswers={loading ? undefined : unanswered.length} />
                <SheetSearch />
            </header>

            {next && <NextEvent next={next} clubEvent={nextClubEvent} />}
            {!next && !loading && (
                <section className="bg-hero rounded-2xl p-7 text-white">
                    <h2 className="text-2xl font-bold">{t("home.noNext")}</h2>
                    <p className="text-hero-muted mt-1">{t("home.noNextHint")}</p>
                </section>
            )}

            <OfflineSetlistsCard />
            <WeekStaff events={events} />

            <div className="grid gap-x-10 gap-y-8 lg:grid-cols-2">
                {open.length > 0 && (
                    <List title={t("home.open")}>
                        {open.map((event) => (
                            <OpenAnswer key={event.id} event={event} />
                        ))}
                    </List>
                )}
                <News />
                <InventoryAttention />
            </div>
        </div>
    );
};

const Greeting = ({ openAnswers }: { openAnswers?: number }) => {
    const { t } = useTranslation();
    const firstName = useKeycloak().tokenParsed?.given_name;
    return (
        <div>
            <h1 className="text-3xl font-bold md:text-4xl">
                {firstName ? t("home.greeting", { name: firstName }) : t("home.greetingPlain")}
            </h1>
            {openAnswers !== undefined && (
                <p className="text-muted-foreground mt-1">
                    {openAnswers > 0 ? t("home.openAnswers", { count: openAnswers }) : t("home.allAnswered")}
                </p>
            )}
        </div>
    );
};

const SheetSearch = () => {
    const { t } = useTranslation();
    const dispatch = useAppDispatch();
    const navigate = useNavigate();
    const [text, setText] = useState("");
    const search = (event: FormEvent) => {
        event.preventDefault();
        dispatch(setNotesSearchText(text.trim()));
        navigate("/noteManagement/notes");
    };
    return (
        <form
            role="search"
            onSubmit={search}
            className="border-input bg-card focus-within:ring-ring/50 flex h-11 w-full items-center gap-2.5 rounded-lg border px-3.5 focus-within:ring-[3px] sm:w-72"
        >
            <Search className="text-muted-foreground size-4.5 shrink-0" aria-hidden="true" />
            <input
                type="search"
                enterKeyHint="search"
                value={text}
                onChange={(e) => setText(e.target.value)}
                aria-label={t("home.searchSheets")}
                placeholder={t("home.searchSheets")}
                className="placeholder:text-muted-foreground min-w-0 flex-1 bg-transparent text-base outline-none"
            />
        </form>
    );
};

const List = ({ title, children }: { title: string; children: ReactNode }) => (
    <section>
        <h2 className="mb-1 text-xl font-bold">{title}</h2>
        <ul className="divide-y">{children}</ul>
    </section>
);

const Entry = ({ to, title, detail }: { to: string; title: string; detail: string }) => (
    <li>
        <Link to={to} className="group block py-3.5">
            <span className="block font-semibold group-hover:underline">{title}</span>
            <span className="text-muted-foreground block text-sm">{detail}</span>
        </Link>
    </li>
);

const OpenAnswer = ({ event }: { event: ClubEventModel }) => {
    const { formatDateCompact } = useDateFormat();
    return (
        <li className="flex flex-wrap items-center justify-between gap-3 py-3.5">
            <div className="min-w-0">
                <Link to={`/clubs/${event.clubId}?section=termine&event=${event.id}`} className="font-semibold hover:underline">
                    {event.summary}
                </Link>
                <p className="text-muted-foreground text-sm">
                    {[formatDateCompact(event.startDate), event.clubName].filter(Boolean).join(" · ")}
                </p>
            </div>
            <ClubEventResponseControls event={event} />
        </li>
    );
};

const News = () => {
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const user = useKeycloak();
    const { data: unread } = useUnreadSummary();
    const { data: posts } = useQuery({
        queryKey: ["pinboard-recent", user.subject],
        queryFn: async () => axios.get<PinboardPost[]>(`${apiURL}/v1/users/${user.subject}/pinboard/recent`),
        enabled: !!user.subject,
    });
    const chats = (unread?.data?.byClub ?? []).filter((entry) => entry.unread > 0);
    const recent = posts?.data ?? [];

    return (
        <List title={t("home.news")}>
            {chats.length === 0 && recent.length === 0 && (
                <li className="text-muted-foreground py-3.5">{t("home.newsEmpty")}</li>
            )}
            {chats.map((entry) => (
                <Entry
                    key={entry.clubId}
                    to={`/myMessages?clubId=${entry.clubId}`}
                    title={t("home.unread", { count: entry.unread })}
                    detail={entry.clubName}
                />
            ))}
            {recent.map((post) => (
                <Entry
                    key={post.id}
                    to={`/clubs/${post.clubId}?section=pinnwand`}
                    title={post.title}
                    detail={[post.clubName, post.authorName, formatDateOnly(post.createdAt)].filter(Boolean).join(" · ")}
                />
            ))}
        </List>
    );
};

/** Only takes up space when a sweep actually left something to sort out. */
const InventoryAttention = () => {
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const { data } = $api.useQuery("get", "/v1/inventory/attention");
    const missing = (data?.missing ?? []).slice(0, 5);
    const incomplete = (data?.incomplete ?? []).slice(0, 5);
    if (missing.length + incomplete.length === 0) return null;

    return (
        <List title={t("home.inventory")}>
            {missing.map((entry) => (
                <Entry
                    key={`missing-${entry.noteId}`}
                    to={`/noteManagement/notes/${entry.noteId}`}
                    title={entry.name ?? ""}
                    detail={[
                        t("dashboard.inventoryMissing", { folder: entry.folderName ?? "" }),
                        entry.lastSeenAt &&
                            t("dashboard.inventoryLastSeen", {
                                folder: entry.lastSeenFolderName ?? "",
                                date: formatDateOnly(entry.lastSeenAt),
                            }),
                    ]
                        .filter(Boolean)
                        .join(" · ")}
                />
            ))}
            {incomplete.map((entry) => (
                <Entry
                    key={`incomplete-${entry.noteId}`}
                    to={`/noteManagement/notes/${entry.noteId}`}
                    title={entry.name ?? ""}
                    detail={t("dashboard.inventoryIncomplete", { folder: entry.folderName ?? "" })}
                />
            ))}
        </List>
    );
};
