import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Loader2, MicOff, Minus, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/src/lib/utils"
import { noteName } from "@/src/instruments/noteNames"
import { ToggleRow } from "./ToggleRow"
import { clampA4, MAX_A4, MIN_A4, toPitch, type Transposition, TRANSPOSITIONS } from "./tuning"
import { useTuner } from "./useTuner"

/** Within this many cents a note counts as in tune. */
const IN_TUNE_CENTS = 5

type Props = {
    a4: number
    transposition: Transposition
    onA4Change: (a4: number) => void
    onTranspositionChange: (transposition: Transposition) => void
}

export const TunerTab = ({ a4, transposition, onA4Change, onTranspositionChange }: Props) => {
    const { t } = useTranslation()
    const [attempt, setAttempt] = useState(0)
    const state = useTuner(attempt)

    return (
        <div className="space-y-4">
            {state.status === "starting" && (
                <p role="status" className="flex h-36 items-center justify-center gap-2 text-sm text-muted-foreground">
                    <Loader2 className="size-4 animate-spin" /> {t("practiceTools.tuner.starting")}
                </p>
            )}
            {state.status === "listening" && <Reading hz={state.hz} a4={a4} transposition={transposition} />}
            {(state.status === "denied" || state.status === "noMicrophone" || state.status === "failed") && (
                <div role="alert" className="flex min-h-36 flex-col items-center justify-center gap-3 text-center text-sm">
                    <MicOff className="size-6 opacity-70" />
                    <p>{t(`practiceTools.tuner.${state.status}`)}</p>
                    <Button variant="outline" size="lg" onClick={() => setAttempt((a) => a + 1)}>
                        {t("practiceTools.tuner.retry")}
                    </Button>
                </div>
            )}

            <div className="flex items-center justify-between gap-2 text-sm">
                <span>{t("practiceTools.tuner.concertPitch")}</span>
                <span className="flex items-center gap-1">
                    <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.tuner.lowerPitch")} disabled={a4 <= MIN_A4} onClick={() => onA4Change(clampA4(a4 - 1))}>
                        <Minus />
                    </Button>
                    <span className="w-16 text-center font-semibold tabular-nums" data-testid="tuner-a4">{a4} Hz</span>
                    <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.tuner.higherPitch")} disabled={a4 >= MAX_A4} onClick={() => onA4Change(clampA4(a4 + 1))}>
                        <Plus />
                    </Button>
                </span>
            </div>
            <div className="space-y-1 text-sm">
                <span>{t("practiceTools.tuner.transposition")}</span>
                <ToggleRow<Transposition>
                    label={t("practiceTools.tuner.transposition")}
                    value={transposition}
                    onChange={onTranspositionChange}
                    options={(Object.keys(TRANSPOSITIONS) as Transposition[]).map((value) => ({
                        value,
                        label: t(`practiceTools.tuner.transpositions.${value}`),
                    }))}
                />
            </div>
            <p className="text-xs text-muted-foreground">{t("practiceTools.tuner.privacy")}</p>
        </div>
    )
}

const Reading = ({ hz, a4, transposition }: { hz: number | null; a4: number; transposition: Transposition }) => {
    const { t, i18n } = useTranslation()
    if (hz === null) {
        return <p className="flex h-36 items-center justify-center text-sm text-muted-foreground">{t("practiceTools.tuner.playNote")}</p>
    }
    const { midi, cents } = toPitch(hz, a4, transposition)
    const rounded = Math.round(cents)
    const inTune = Math.abs(cents) <= IN_TUNE_CENTS
    const verdict = inTune ? "inTune" : cents < 0 ? "flat" : "sharp"
    const number = new Intl.NumberFormat(i18n.language, { minimumFractionDigits: 1, maximumFractionDigits: 1 })
    return (
        <div className="flex h-36 flex-col items-center justify-center gap-2">
            <div className="text-4xl font-semibold whitespace-nowrap" data-testid="tuner-note">{noteName(midi, i18n.language)}</div>
            <div className="relative h-6 w-full rounded-md bg-muted" aria-hidden>
                <div className="absolute inset-y-0 rounded-sm bg-green-600/30" style={{ left: `${50 - IN_TUNE_CENTS}%`, width: `${2 * IN_TUNE_CENTS}%` }} />
                <div className="absolute inset-y-0 left-1/2 w-px bg-foreground/50" />
                <div
                    className={cn("absolute -inset-y-1 w-1 -translate-x-1/2 rounded-full transition-[left] duration-75", inTune ? "bg-green-600" : "bg-foreground")}
                    style={{ left: `${50 + cents}%` }}
                />
            </div>
            <div className="flex w-full justify-between text-sm tabular-nums">
                <span data-testid="tuner-cents">{t("practiceTools.tuner.cents", { value: `${rounded > 0 ? "+" : rounded < 0 ? "−" : ""}${Math.abs(rounded)}` })}</span>
                <span className={cn("font-medium", inTune && "text-green-700 dark:text-green-500")}>{t(`practiceTools.tuner.${verdict}`)}</span>
                <span className="text-muted-foreground">{number.format(hz)} Hz</span>
            </div>
        </div>
    )
}
