import { useTranslation } from "react-i18next";
import { useOnlineStatus } from "@/src/offline/useOnlineStatus";
import { useSyncStatus } from "@/src/offline/syncStore";
import { useDateFormat } from "@/src/hooks/useDateFormat";

/** Only visible while offline; navigation and profile live in the SideBar. */
export const OfflineBanner = () => {
    const { t } = useTranslation();
    const { formatDateTime } = useDateFormat();
    const isOnline = useOnlineStatus();
    const { lastSyncedAt } = useSyncStatus();
    if (isOnline) return null;

    return (
        <div role="status" className="bg-brass text-brass-foreground px-3 py-1.5 text-center text-sm font-medium">
            {t("offline.banner")}
            {lastSyncedAt ? ` · ${t("offline.lastSynced", { time: formatDateTime(lastSyncedAt) })}` : ""}
        </div>
    );
};
