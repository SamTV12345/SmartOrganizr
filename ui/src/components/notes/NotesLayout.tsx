import { Link, Outlet, useLocation } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { ClipboardCheck } from "lucide-react";
import { cn } from "@/src/lib/utils";
import { buttonVariants } from "@/components/ui/button";
import { TabLinks } from "@/src/components/layout/TabLinks";

const TABS = [
    { to: "/noteManagement/folders", labelKey: "folders" },
    { to: "/noteManagement/notes", labelKey: "sheets.search" },
    { to: "/noteManagement/authors", labelKey: "authors" },
    { to: "/noteManagement/concerts", labelKey: "concerts" },
    { to: "/noteManagement/io", labelKey: "io" },
];

/** Common frame of the sheet music library; each tab is its own route. */
export const NotesLayout = () => {
    const { t } = useTranslation();
    const { pathname } = useLocation();
    // Older links use /search for the same page.
    const current = pathname.replace("/noteManagement/search", "/noteManagement/notes");
    return (
        <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-3xl font-bold md:text-4xl">{t("sheets.title")}</h1>
                <Link to="/inventory" className={cn(buttonVariants({ variant: "outline" }))}>
                    <ClipboardCheck /> {t("sheets.startInventory")}
                </Link>
            </div>
            <TabLinks
                label={t("sheets.sections")}
                className="border-b"
                tabs={TABS.map((tab) => ({ to: tab.to, label: t(tab.labelKey), active: current.startsWith(tab.to) }))}
            />
            <Outlet />
        </div>
    );
};
