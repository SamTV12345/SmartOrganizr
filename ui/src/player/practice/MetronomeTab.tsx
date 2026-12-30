import { useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import { Minus, Play, Plus, Square, Volume2, VolumeX } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { BeatIndicator } from "./BeatIndicator"
import { addTap, clampBeats, clampBpm, MAX_BEATS, MAX_BPM, MIN_BPM, tapBpm } from "./tempo"
import type { useMetronome } from "./useMetronome"

type Props = {
    metronome: ReturnType<typeof useMetronome>
    muted: boolean
    onMutedChange: (muted: boolean) => void
}

export const MetronomeTab = ({ metronome, muted, onMutedChange }: Props) => {
    const { t } = useTranslation()
    const { engine, tempo, changeTempo, running, toggle, unavailable, saveState, canSave } = metronome
    const taps = useRef<number[]>([])
    const setBpm = (bpm: number) => changeTempo({ ...tempo, bpm: clampBpm(bpm) })
    const setBeats = (beats: number) => changeTempo({ ...tempo, beatsPerBar: clampBeats(beats) })

    const tap = (time: number) => {
        taps.current = addTap(taps.current, time)
        const bpm = tapBpm(taps.current)
        if (bpm) setBpm(bpm)
    }

    return (
        <div className="space-y-4">
            <BeatIndicator engine={engine} beats={tempo.beatsPerBar} />

            <div className="flex items-center justify-center gap-2">
                <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.slower")} disabled={tempo.bpm <= MIN_BPM} onClick={() => setBpm(tempo.bpm - 1)}>
                    <Minus />
                </Button>
                <TempoInput bpm={tempo.bpm} label={t("practiceTools.metronome.tempo")} onCommit={setBpm} />
                <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.faster")} disabled={tempo.bpm >= MAX_BPM} onClick={() => setBpm(tempo.bpm + 1)}>
                    <Plus />
                </Button>
            </div>

            <div className="flex items-center justify-between gap-2 text-sm">
                <span>{t("practiceTools.metronome.beatsPerBar")}</span>
                <span className="flex items-center gap-1">
                    <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.fewerBeats")} disabled={tempo.beatsPerBar <= 1} onClick={() => setBeats(tempo.beatsPerBar - 1)}>
                        <Minus />
                    </Button>
                    <span className="w-8 text-center text-base font-semibold tabular-nums" data-testid="beats-per-bar">
                        {tempo.beatsPerBar}
                    </span>
                    <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.moreBeats")} disabled={tempo.beatsPerBar >= MAX_BEATS} onClick={() => setBeats(tempo.beatsPerBar + 1)}>
                        <Plus />
                    </Button>
                </span>
            </div>

            <div className="flex gap-2">
                <Button size="lg" className="flex-1" onClick={toggle}>
                    {running ? <Square /> : <Play />}
                    {t(running ? "practiceTools.metronome.stop" : "practiceTools.metronome.start")}
                </Button>
                {/* Measured when the finger goes down; click only covers assistive technology. */}
                <Button
                    size="lg"
                    variant="outline"
                    onPointerDown={(e) => tap(e.timeStamp)}
                    onClick={(e) => {
                        if (e.detail === 0) tap(e.timeStamp)
                    }}
                >
                    {t("practiceTools.metronome.tap")}
                </Button>
                <Button
                    size="icon-lg"
                    variant="outline"
                    aria-pressed={muted}
                    aria-label={t("practiceTools.metronome.mute")}
                    title={t("practiceTools.metronome.mute")}
                    onClick={() => onMutedChange(!muted)}
                >
                    {muted ? <VolumeX /> : <Volume2 />}
                </Button>
            </div>

            {unavailable && <p role="alert" className="text-sm text-destructive">{t("practiceTools.metronome.unavailable")}</p>}
            {!canSave ? (
                <p className="text-xs text-muted-foreground">{t("practiceTools.metronome.notSavable")}</p>
            ) : (
                saveState !== "ok" && (
                    <p role="status" className="text-xs text-muted-foreground">
                        {t(saveState === "local" ? "practiceTools.metronome.savedLocally" : "practiceTools.metronome.saveFailed")}
                    </p>
                )
            )}
        </div>
    )
}

/**
 * Plain text field with a number keypad: a number input would react to arrow
 * keys. It gives up the focus as soon as something else is touched, because
 * page-turn pedals are ignored while a field has it.
 */
const TempoInput = ({ bpm, label, onCommit }: { bpm: number; label: string; onCommit: (bpm: number) => void }) => {
    const ref = useRef<HTMLInputElement>(null)
    const [draft, setDraft] = useState<string | null>(null)
    const editing = draft !== null

    useEffect(() => {
        if (!editing) return
        const onPointerDown = (e: PointerEvent) => {
            if (e.target !== ref.current) ref.current?.blur()
        }
        window.addEventListener("pointerdown", onPointerDown, true)
        return () => window.removeEventListener("pointerdown", onPointerDown, true)
    }, [editing])

    return (
        <label className="flex flex-col items-center text-xs text-muted-foreground">
            <Input
                ref={ref}
                inputMode="numeric"
                maxLength={3}
                aria-label={label}
                className="h-12 w-24 select-text text-center text-3xl font-semibold text-foreground tabular-nums md:text-3xl"
                value={draft ?? String(bpm)}
                onFocus={(e) => {
                    setDraft(String(bpm))
                    e.currentTarget.select()
                }}
                onChange={(e) => setDraft(e.target.value.replace(/\D/g, ""))}
                onBlur={() => {
                    if (draft && Number(draft) !== bpm) onCommit(Number(draft))
                    setDraft(null)
                }}
                onKeyDown={(e) => {
                    if (e.key === "Enter") e.currentTarget.blur()
                }}
            />
            {label}
        </label>
    )
}
