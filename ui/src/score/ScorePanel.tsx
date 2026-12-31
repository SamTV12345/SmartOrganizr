import { Minus, Plus } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { PlayerPanel } from "./PlayerPanel"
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
        <PlayerPanel title={t("scoreView.settings")} onClose={onClose}>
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
        </PlayerPanel>
    )
}
