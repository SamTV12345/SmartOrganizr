import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { dismissSyncError, useSyncStatus } from "@/src/offline/syncStore";
import { useAppUpdateAvailable } from "@/src/offline/appUpdateStore";
import { dismissEventReminder, type EventReminder, useEventReminder } from "@/src/notifications/reminderStore";
import { Link } from "react-router-dom";

const SYNC_ERROR_AUTOHIDE_MS = 8000;
const REMINDER_AUTOHIDE_MS = 20000;

// Non-blocking, self-contained status toasts (no toast library in the project):
// offline-sync failures and the "new version available — reload" prompt.
export const AppStatusToasts = () => {
    const { t } = useTranslation();
    const { lastError } = useSyncStatus();
    const updateAvailable = useAppUpdateAvailable();
    const reminder = useEventReminder();

    useEffect(() => {
        if (!reminder) return;
        const timer = window.setTimeout(dismissEventReminder, REMINDER_AUTOHIDE_MS);
        return () => window.clearTimeout(timer);
    }, [reminder]);

    useEffect(() => {
        if (!lastError) return;
        const timer = window.setTimeout(dismissSyncError, SYNC_ERROR_AUTOHIDE_MS);
        return () => window.clearTimeout(timer);
    }, [lastError]);

    if (!lastError && !updateAvailable && !reminder) return null;

    return (
        <div className="fixed bottom-24 left-1/2 md:bottom-4 z-50 flex w-max max-w-[90vw] -translate-x-1/2 flex-col gap-2">
            {lastError && (
                <div role="alert" className="flex items-center gap-3 rounded-md bg-destructive text-background px-4 py-2 text-sm shadow-lg">
                    <span>{t("offline.syncFailed")}</span>
                    <button
                        type="button"
                        onClick={dismissSyncError}
                        aria-label={String(t("offline.dismiss"))}
                        className="cursor-pointer font-bold"
                    >
                        ×
                    </button>
                </div>
            )}
            {reminder && <EventToast reminder={reminder} />}
            {updateAvailable && (
                <div role="status" className="flex items-center gap-3 rounded-md bg-hero-deep px-4 py-2 text-sm text-white shadow-lg">
                    <span>{t("offline.updateAvailable")}</span>
                    <Button size="sm" variant="secondary" onClick={() => window.location.reload()}>
                        {t("offline.reload")}
                    </Button>
                </div>
            )}
        </div>
    );
};

const EventToast = ({ reminder }: { reminder: EventReminder }) => {
    const { t } = useTranslation();
    const conducting = reminder.kind === "conducting";
    return (
        <div role="status" className="flex items-center gap-3 rounded-md bg-primary px-4 py-2 text-sm text-primary-foreground shadow-lg" data-testid="reminder-toast">
            <span>{t(conducting ? "conduct.toast" : "reminders.toast", { summary: reminder.summary })}</span>
            <Link
                to={conducting ? `/play/event/${reminder.clubId}/${reminder.eventId}` : "/dashboard"}
                onClick={dismissEventReminder}
                className="font-semibold underline"
            >
                {t(conducting ? "conduct.join" : "reminders.answer")}
            </Link>
            <button type="button" onClick={dismissEventReminder} aria-label={String(t("offline.dismiss"))} className="cursor-pointer font-bold">
                ×
            </button>
        </div>
    );
};
