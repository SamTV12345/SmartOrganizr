import type { ReactNode } from "react"
import { X } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"

/** A panel over the sheet music in the play mode. Taps on it do not turn the page. */
export const PlayerPanel = ({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) => {
    const { t } = useTranslation()
    return (
        <div
            role="dialog"
            aria-label={title}
            className="absolute right-3 top-14 max-h-[calc(100%-4rem)] w-80 max-w-[calc(100vw-1.5rem)] space-y-3 overflow-y-auto rounded-lg border bg-background p-4 text-sm text-foreground shadow-xl"
            onPointerDown={(e) => e.stopPropagation()}
            onPointerUp={(e) => e.stopPropagation()}
        >
            <div className="flex items-center justify-between">
                <h2 className="font-semibold">{title}</h2>
                <Button variant="ghost" size="icon-lg" aria-label={t("player.close")} onClick={onClose}>
                    <X />
                </Button>
            </div>
            {children}
        </div>
    )
}
