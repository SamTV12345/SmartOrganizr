import { Minus, Plus, X } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import type { ScoreTransposition } from "./transpose"
import { TranspositionControls } from "./TranspositionControls"

export const DEFAULT_SCORE_ZOOM = 1
const ZOOM_STEP = 0.1
const MIN_ZOOM = 0.5
const MAX_ZOOM = 2

type Props = {
    transposition: ScoreTransposition
    zoom: number
    onTranspositionChange: (value: ScoreTransposition) => void
    onZoomChange: (zoom: number) => void
    onClose: () => void
}

/** Settings for read notes in the play mode. */
export const ScorePanel = ({ transposition, zoom, onTranspositionChange, onZoomChange, onClose }: Props) => {
    const { t } = useTranslation()
    const changeZoom = (step: number) => onZoomChange(Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, Math.round((zoom + step) * 10) / 10)))
    return (
        <div
            role="dialog"
            aria-label={t("scoreView.settings")}
            className="absolute right-3 top-14 max-h-[calc(100%-4rem)] w-80 max-w-[calc(100vw-1.5rem)] space-y-3 overflow-y-auto rounded-lg border bg-background p-4 text-sm text-foreground shadow-xl"
            onPointerDown={(e) => e.stopPropagation()}
            onPointerUp={(e) => e.stopPropagation()}
        >
            <div className="flex items-center justify-between">
                <h2 className="font-semibold">{t("scoreView.settings")}</h2>
                <Button variant="ghost" size="icon-lg" aria-label={t("player.close")} onClick={onClose}>
                    <X />
                </Button>
            </div>
            <TranspositionControls value={transposition} onChange={onTranspositionChange} />
            <div className="flex items-center justify-between gap-2">
                <span>{t("scoreView.size")}</span>
                <span className="flex items-center gap-1">
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.smaller")} disabled={zoom <= MIN_ZOOM} onClick={() => changeZoom(-ZOOM_STEP)}>
                        <Minus />
                    </Button>
                    <span className="w-12 text-center tabular-nums">{Math.round(zoom * 100)} %</span>
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.larger")} disabled={zoom >= MAX_ZOOM} onClick={() => changeZoom(ZOOM_STEP)}>
                        <Plus />
                    </Button>
                </span>
            </div>
            <p className="text-xs text-muted-foreground">{t("noteScore.check")}</p>
        </div>
    )
}
