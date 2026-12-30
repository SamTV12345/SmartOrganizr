import { useEffect, useRef } from "react";
import { Link } from "react-router-dom";
import { cn } from "@/src/lib/utils";

export type TabLink = { to: string; label: string; active: boolean };

/** Underlined tabs that are real links; scrolls sideways when they do not fit. */
export const TabLinks = ({ label, tabs, className }: { label: string; tabs: TabLink[]; className?: string }) => {
    const nav = useRef<HTMLElement>(null);
    const activeIndex = tabs.findIndex((tab) => tab.active);
    // Keeps the current tab in view on phones, without moving the page itself.
    useEffect(() => {
        const bar = nav.current;
        const tab = bar?.children[activeIndex] as HTMLElement | undefined;
        if (bar && tab) bar.scrollLeft = tab.offsetLeft - bar.offsetLeft - (bar.clientWidth - tab.clientWidth) / 2;
    }, [activeIndex]);

    return (
        <nav ref={nav} aria-label={label} className={cn("flex gap-6 overflow-x-auto [scrollbar-width:none] md:gap-7", className)}>
            {tabs.map((tab) => (
                <Link
                    key={tab.to}
                    to={tab.to}
                    aria-current={tab.active ? "page" : undefined}
                    className={cn(
                        "focus-visible:ring-ring shrink-0 border-b-3 py-2.5 outline-none focus-visible:ring-2 focus-visible:ring-inset",
                        tab.active
                            ? "border-brass text-foreground font-bold"
                            : "text-muted-foreground hover:text-foreground border-transparent",
                    )}
                >
                    {tab.label}
                </Link>
            ))}
        </nav>
    );
};
