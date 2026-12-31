import { disablePush } from "@/src/notifications/push";
import { FC, ReactNode } from "react";
import { NavLink, useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import {
    CalendarDays,
    ChevronsUpDown,
    ClipboardCheck,
    FileMusic,
    House,
    LogOut,
    Menu,
    MessageSquare,
    Music,
    Plus,
    UserRound,
    UserRoundCog,
    Users,
    type LucideIcon,
} from "lucide-react";
import { useAppDispatch, useAppSelector } from "@/src/store/hooks";
import { setSideBarCollapsed } from "@/src/store/CommonSlice";
import { useKeycloak } from "@/src/Keycloak/useKeycloak";
import { http as axios } from "@/src/api/client";
import { apiURL, uiURL } from "@/src/Keycloak";
import { accountURL } from "@/src/index";
import { Club } from "@/src/models/Club";
import { User } from "@/src/models/User";
import { useUnreadSummary } from "@/src/notifications/useUnreadSummary";
import { cn } from "@/src/lib/utils";
import { initialsOf } from "@/src/utils/Initials";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Sheet, SheetContent, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

const useClubs = () => {
    const user = useKeycloak();
    const { data } = useQuery({
        queryKey: ["clubs"],
        queryFn: async () => axios.get<Club[]>(`${apiURL}/v1/clubs/${user.subject}`),
    });
    return data?.data ?? [];
};

const useUnreadTotal = () => useUnreadSummary().data?.data?.total ?? 0;

const UnreadBadge = ({ count, className }: { count: number; className?: string }) =>
    count > 0 ? (
        <span
            className={cn(
                "bg-brass text-brass-foreground inline-flex min-w-5 items-center justify-center rounded-full px-1.5 text-xs font-bold",
                className,
            )}
        >
            {count > 99 ? "99+" : count}
        </span>
    ) : null;

type ItemProps = { to: string; label: string; icon: ReactNode; badge?: number; onNavigate?: () => void };

const Item: FC<ItemProps> = ({ to, label, icon, badge = 0, onNavigate }) => (
    <li>
        <NavLink
            to={to}
            onClick={onNavigate}
            className={({ isActive }) =>
                cn(
                    "focus-visible:ring-sidebar-ring hover:bg-sidebar-accent/60 flex min-h-11 items-center gap-3 rounded-lg px-2.5 text-[15px] outline-none focus-visible:ring-2",
                    isActive && "bg-sidebar-accent text-sidebar-accent-foreground font-semibold",
                )
            }
        >
            <span className="flex w-6 shrink-0 justify-center [&_svg]:size-5">{icon}</span>
            <span className="min-w-0 flex-1 truncate">{label}</span>
            <UnreadBadge count={badge} />
        </NavLink>
    </li>
);

const Logo = () => (
    <svg viewBox="0 0 26 26" className="size-7 shrink-0" aria-hidden="true">
        <path d="M1 5h24M1 9.5h24M1 14h24M1 18.5h24M1 23h24" stroke="#7fa0ac" strokeWidth="1.4" />
        <ellipse cx="11" cy="16.4" rx="4.6" ry="3.5" transform="rotate(-20 11 16.4)" fill="var(--brass)" />
        <path d="M15.2 15V2.5" stroke="var(--brass)" strokeWidth="1.8" />
    </svg>
);

const ProfileMenu = ({ onNavigate }: { onNavigate?: () => void }) => {
    const { t } = useTranslation();
    const keycloak = useKeycloak();
    const navigate = useNavigate();
    const { data } = useQuery<User>({
        queryKey: ["user"],
        queryFn: async () => axios.get(`${apiURL}/v1/users/me`).then((response) => response.data),
        enabled: keycloak.authenticated,
    });
    // The next person on this device must not get the notifications of this one.
    const signOut = () =>
        disablePush(keycloak.subject ?? "")
            .catch(() => undefined)
            .finally(() => void keycloak.logout({ redirectUri: uiURL }));
    const name = [keycloak.tokenParsed?.given_name, keycloak.tokenParsed?.family_name].filter(Boolean).join(" ");

    return (
        <DropdownMenu>
            <DropdownMenuTrigger className="focus-visible:ring-sidebar-ring hover:bg-sidebar-accent/60 flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-lg px-1.5 text-left text-[15px] text-white outline-none focus-visible:ring-2">
                <Avatar className="size-8">
                    <AvatarImage src={data?.profilePicUrl} />
                    <AvatarFallback className="bg-brass text-brass-foreground text-xs font-bold">
                        {initialsOf(name)}
                    </AvatarFallback>
                </Avatar>
                <span className="min-w-0 flex-1 truncate">{name || t("nav.profile")}</span>
                <ChevronsUpDown className="size-4 opacity-70" />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start" side="top" className="w-60">
                <DropdownMenuItem
                    onClick={() => {
                        navigate("/profile/edit");
                        onNavigate?.();
                    }}
                >
                    <UserRound /> {t("nav.profile")}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={() => window.open(accountURL, "_blank", "noopener")}>
                    <UserRoundCog /> {t("accountSettings")}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={signOut}>
                    <LogOut /> {t("signOut")}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
};

const SidebarContent = ({ onNavigate }: { onNavigate?: () => void }) => {
    const { t } = useTranslation();
    const clubs = useClubs();
    const unread = useUnreadTotal();

    return (
        <nav aria-label={t("nav.navigation")} className="flex h-full min-h-0 flex-col gap-6 px-3 py-5">
            <NavLink
                to="/dashboard"
                onClick={onNavigate}
                className="font-heading flex items-center gap-2.5 px-2 text-xl font-bold tracking-tight text-white"
            >
                <Logo />
                SmartOrganizr
            </NavLink>
            <div className="min-h-0 flex-1 space-y-6 overflow-y-auto">
                <ul className="space-y-0.5">
                    <Item to="/dashboard" label={t("nav.start")} icon={<House />} onNavigate={onNavigate} />
                    <Item to="/myDates" label={t("my-dates")} icon={<CalendarDays />} onNavigate={onNavigate} />
                    <Item
                        to="/myMessages"
                        label={t("nav.messages")}
                        icon={<MessageSquare />}
                        badge={unread}
                        onNavigate={onNavigate}
                    />
                    <Item to="/noteManagement" label={t("nav.sheets")} icon={<FileMusic />} onNavigate={onNavigate} />
                    <Item to="/inventory" label={t("inventory.title")} icon={<ClipboardCheck />} onNavigate={onNavigate} />
                </ul>
                <div>
                    <p className="text-sidebar-foreground/75 px-2.5 pb-2 text-[13px]">{t("nav.clubs")}</p>
                    <ul className="space-y-0.5">
                        {clubs.map((club) => (
                            <Item
                                key={club.id}
                                to={`/clubs/${club.id}`}
                                label={club.name}
                                onNavigate={onNavigate}
                                icon={
                                    <span className="bg-sidebar-accent flex size-6 items-center justify-center rounded-md text-[11px] font-bold text-white">
                                        {initialsOf(club.name)}
                                    </span>
                                }
                            />
                        ))}
                        <Item to="/createClub" label={t("create-club")} icon={<Plus />} onNavigate={onNavigate} />
                    </ul>
                </div>
            </div>
            <div className="space-y-0.5">
                <ul>
                    <Item to="/help" label={t("help.instruments")} icon={<Music />} onNavigate={onNavigate} />
                </ul>
                <ProfileMenu onNavigate={onNavigate} />
            </div>
        </nav>
    );
};

/** Fixed navigation on desktop; on phones the "more" tab opens it as a sheet. */
export const SideBar = () => {
    const { t } = useTranslation();
    const dispatch = useAppDispatch();
    const open = useAppSelector((state) => state.commonReducer.sideBarCollapsed);
    const setOpen = (value: boolean) => dispatch(setSideBarCollapsed(value));

    return (
        <>
            <aside className="bg-sidebar text-sidebar-foreground hidden h-full w-62 shrink-0 md:block">
                <SidebarContent />
            </aside>
            <Sheet open={open} onOpenChange={setOpen}>
                <SheetContent side="left" className="bg-sidebar text-sidebar-foreground border-0 p-0">
                    <SheetHeader className="sr-only">
                        <SheetTitle>{t("nav.navigation")}</SheetTitle>
                    </SheetHeader>
                    <SidebarContent onNavigate={() => setOpen(false)} />
                </SheetContent>
            </Sheet>
        </>
    );
};

const TAB = "flex min-w-0 flex-col items-center gap-0.5 rounded-lg py-1.5 text-xs font-medium outline-none focus-visible:ring-2 focus-visible:ring-sidebar-ring";

const Tab = ({ to, label, icon: Icon, badge = 0 }: { to: string; label: string; icon: LucideIcon; badge?: number }) => (
    <NavLink to={to} className={({ isActive }) => cn(TAB, isActive && "text-brass-soft font-bold")}>
        <span className="relative">
            <Icon className="size-6" strokeWidth={1.8} />
            <UnreadBadge count={badge} className="absolute -top-1.5 left-3.5" />
        </span>
        {label}
    </NavLink>
);

/** The five places people go to on a phone. */
export const BottomNav = () => {
    const { t } = useTranslation();
    const dispatch = useAppDispatch();
    const clubs = useClubs();
    const unread = useUnreadTotal();
    const inClub = useLocation().pathname.startsWith("/clubs/");

    return (
        <nav
            aria-label={t("nav.quick")}
            className="bg-sidebar text-sidebar-foreground grid shrink-0 grid-cols-5 px-1.5 pt-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))] md:hidden"
        >
            <Tab to="/dashboard" label={t("nav.start")} icon={House} />
            {clubs.length > 1 ? (
                // Several clubs: the sheet lists them, guessing one would be wrong half the time.
                <button
                    type="button"
                    className={cn(TAB, "cursor-pointer", inClub && "text-brass-soft font-bold")}
                    onClick={() => dispatch(setSideBarCollapsed(true))}
                >
                    <Users className="size-6" strokeWidth={1.8} />
                    {t("nav.clubs")}
                </button>
            ) : (
                <Tab to={clubs[0] ? `/clubs/${clubs[0].id}` : "/createClub"} label={t("nav.club")} icon={Users} />
            )}
            <Tab to="/noteManagement" label={t("nav.sheets")} icon={FileMusic} />
            <Tab to="/myMessages" label={t("nav.chat")} icon={MessageSquare} badge={unread} />
            <button type="button" className={cn(TAB, "cursor-pointer")} onClick={() => dispatch(setSideBarCollapsed(true))}>
                <Menu className="size-6" strokeWidth={1.8} />
                {t("nav.more")}
            </button>
        </nav>
    );
};
