import { useId } from "react"
import { useTranslation } from "react-i18next"
import { Play, Square } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { clampBpm } from "@/src/player/practice/tempo"
import { NumberField, TempoControl } from "@/src/player/practice/TempoControl"
import type { ScorePlayback } from "./useScorePlayback"

type Props = { playback: ScorePlayback; bpm: number; onBpmChange: (bpm: number) => void }

const BEAT_NAMES: [number, string][] = [
    [1 / 2, "scorePlay.beatHalf"],
    [3 / 8, "scorePlay.beatDotted"],
    [1 / 8, "scorePlay.beatEighth"],
]

/** Start, tempo and section for listening to read notes. */
export const PlaybackControls = ({ playback, bpm, onBpmChange }: Props) => {
    const { t } = useTranslation()
    const { running, toggle, beat, countIn, setCountIn, loop, setLoop, from, to, chooseFrom, chooseTo, unavailable } = playback
    const beatName = BEAT_NAMES.find(([length]) => Math.abs(length - beat) < 1e-6)?.[1] ?? "scorePlay.beatQuarter"
    return (
        <div className="space-y-4 text-sm">
            <Button size="lg" className="w-full" variant={running ? "outline" : "default"} onClick={toggle}>
                {running ? <Square className="mr-2 size-4" /> : <Play className="mr-2 size-4" />}
                {t(running ? "scorePlay.stop" : "scorePlay.start")}
            </Button>
            {unavailable && <p role="alert" className="text-destructive">{t("scorePlay.noSound")}</p>}
            <div className="space-y-1">
                <TempoControl bpm={bpm} onChange={(value) => onBpmChange(clampBpm(value))} />
                <p className="text-center text-xs text-muted-foreground">{t("scorePlay.tempoHint", { beat: t(beatName) })}</p>
            </div>
            <div className="flex justify-center gap-6">
                <NumberField small value={from} label={t("scorePlay.fromMeasure")} onCommit={chooseFrom} />
                <NumberField small value={to} label={t("scorePlay.toMeasure")} onCommit={chooseTo} />
            </div>
            <div className="flex flex-wrap justify-center gap-x-6 gap-y-2">
                <Choice label={t("scorePlay.countIn")} checked={countIn} onChange={setCountIn} />
                <Choice label={t("scorePlay.loop")} checked={loop} onChange={setLoop} />
            </div>
        </div>
    )
}

const Choice = ({ label, checked, onChange }: { label: string; checked: boolean; onChange: (checked: boolean) => void }) => {
    const id = useId()
    return (
        <span className="flex items-center gap-2">
            <Checkbox id={id} checked={checked} onCheckedChange={(value) => onChange(value === true)} />
            <label htmlFor={id} className="py-2">{label}</label>
        </span>
    )
}
