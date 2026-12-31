import { useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import { Minus, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { MAX_BPM, MIN_BPM } from "./tempo"

/** Beats per minute, by typing or step by step. The caller keeps them in range. */
export const TempoControl = ({ bpm, onChange }: { bpm: number; onChange: (bpm: number) => void }) => {
    const { t } = useTranslation()
    return (
        <div className="flex items-center justify-center gap-2">
            <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.slower")} disabled={bpm <= MIN_BPM} onClick={() => onChange(bpm - 1)}>
                <Minus />
            </Button>
            <NumberField value={bpm} label={t("practiceTools.metronome.tempo")} onCommit={onChange} />
            <Button variant="outline" size="icon-lg" aria-label={t("practiceTools.metronome.faster")} disabled={bpm >= MAX_BPM} onClick={() => onChange(bpm + 1)}>
                <Plus />
            </Button>
        </div>
    )
}

type NumberFieldProps = { value: number; label: string; onCommit: (value: number) => void; small?: boolean }

/**
 * Plain text field with a number keypad: a number input would react to arrow
 * keys. It gives up the focus as soon as something else is touched, because
 * page-turn pedals are ignored while a field has it.
 */
export const NumberField = ({ value, label, onCommit, small = false }: NumberFieldProps) => {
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
                className={`select-text text-center font-semibold text-foreground tabular-nums ${small ? "h-10 w-16 text-base" : "h-12 w-24 text-3xl md:text-3xl"}`}
                value={draft ?? String(value)}
                onFocus={(e) => {
                    setDraft(String(value))
                    e.currentTarget.select()
                }}
                onChange={(e) => setDraft(e.target.value.replace(/\D/g, ""))}
                onBlur={() => {
                    if (draft && Number(draft) !== value) onCommit(Number(draft))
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
