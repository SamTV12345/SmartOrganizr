import { Minus, Plus } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { ToggleRow } from "@/src/player/practice/ToggleRow"
import { type Transposition, TRANSPOSITIONS } from "@/src/player/practice/tuning"
import type { ScoreTransposition } from "./transpose"

type Props = { value: ScoreTransposition; onChange: (value: ScoreTransposition) => void }

/** Says for which instrument the notes are and who plays from them. */
export const TranspositionControls = ({ value, onChange }: Props) => {
    const { t } = useTranslation()
    const options = (Object.keys(TRANSPOSITIONS) as Transposition[]).map((kind) => ({
        value: kind,
        label: t(`practiceTools.tuner.transpositions.${kind}`),
    }))
    const row = (field: "from" | "to", label: string) => (
        <div className="space-y-1">
            <span>{label}</span>
            <ToggleRow<Transposition> label={label} value={value[field]} options={options} onChange={(kind) => onChange({ ...value, [field]: kind })} />
        </div>
    )
    return (
        <div className="space-y-3 text-sm">
            {row("from", t("scoreView.writtenFor"))}
            {row("to", t("scoreView.playedOn"))}
            <div className="flex items-center justify-between gap-2">
                <span>{t("scoreView.octave")}</span>
                <span className="flex items-center gap-1">
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.octaveDown")} disabled={value.octave <= -2} onClick={() => onChange({ ...value, octave: value.octave - 1 })}>
                        <Minus />
                    </Button>
                    <span className="w-8 text-center tabular-nums">{value.octave > 0 ? `+${value.octave}` : value.octave}</span>
                    <Button variant="outline" size="icon-lg" aria-label={t("scoreView.octaveUp")} disabled={value.octave >= 2} onClick={() => onChange({ ...value, octave: value.octave + 1 })}>
                        <Plus />
                    </Button>
                </span>
            </div>
        </div>
    )
}
