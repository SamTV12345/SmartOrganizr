import { Minus, Plus } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { PlayerPanel } from "./PlayerPanel"
import type { ScoreTransposition } from "./transpose"
import { TranspositionControls } from "./TranspositionControls"

export const DEFAULT_SCORE_SCALE = 1
const SCALE_STEP = 0.1
const MIN_SCALE = 0.5
const MAX_SCALE = 2

type Props = {
    transposition: ScoreTransposition
    scale: number
    onTranspositionChange: (value: ScoreTransposition) => void
    onScaleChange: (scale: number) => void
    onClose: () => void
}

/** Settings for read notes in the play mode. */
export const ScorePanel = ({ transposition, scale, onTranspositionChange, onScaleChange, onClose }: Props) => {
    const { t } = useTranslation()
    const changeScale = (step: number) => onScaleChange(Math.min(MAX_SCALE, Math.max(MIN_SCALE, Math.round((scale + step) * 10) / 10)))
    return (
        <PlayerPanel title={t("scoreView.settings")} onClose={onClose}>
            <TranspositionControls value={transposition} onChange={onTranspositionChange} />
            <div className="flex items-center justify-between gap-2">
                <span>{t("scoreView.size")}</span>
                <span className="flex items-center gap-1">
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.smaller")} disabled={scale <= MIN_SCALE} onClick={() => changeScale(-SCALE_STEP)}>
                        <Minus />
                    </Button>
                    <span className="w-12 text-center tabular-nums">{Math.round(scale * 100)} %</span>
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.larger")} disabled={scale >= MAX_SCALE} onClick={() => changeScale(SCALE_STEP)}>
                        <Plus />
                    </Button>
                </span>
            </div>
            <p className="text-xs text-muted-foreground">{t("noteScore.check")}</p>
        </PlayerPanel>
    )
}
