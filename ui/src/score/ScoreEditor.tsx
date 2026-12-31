import { type ReactNode, useEffect, useMemo } from "react"
import { useTranslation } from "react-i18next"
import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, Minus, Plus, Trash2, Undo2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { applyEdit, describeNote, type Edit, KINDS, type NoteInfo, type Sign, stepFrom } from "./edit"
import { parseMusicXml, readScore } from "./scoreNotes"
import type { useScoreDraft } from "./useScoreDraft"

type Props = {
    draft: ReturnType<typeof useScoreDraft>
    selected: number | undefined
    transposed: boolean
    onSelect: (index: number | undefined) => void
    onDone: () => void
}

/** "3/8" for 0.375; lengths from tuplets are rounded to something readable. */
export const formatLength = (length: number): string => {
    const denominator = [1, 2, 4, 8, 16, 32, 3, 6, 12, 24, 48].find((d) => Math.abs(length * d - Math.round(length * d)) < 1e-4)
    if (!denominator) return `≈ ${length.toFixed(2)}`
    const count = Math.round(length * denominator)
    return denominator === 1 ? String(count) : `${count}/${denominator}`
}

/** Tools for correcting read notes. They stay at the bottom of the screen while the notes scroll. */
export const ScoreEditor = ({ draft, selected, transposed, onSelect, onDone }: Props) => {
    const { t } = useTranslation()
    const { musicXml, change, undo } = draft
    const score = useMemo(() => readScore(parseMusicXml(musicXml)), [musicXml])
    const info = selected === undefined ? undefined : describeNote(score, selected)

    const edit = (step: Edit) => {
        if (selected === undefined) return
        const result = applyEdit(musicXml, selected, step)
        change(result.musicXml)
        onSelect(result.selected)
    }
    const step = (direction: 1 | -1) => {
        const index = stepFrom(score, selected, direction)
        if (index !== undefined) onSelect(index)
    }
    useEditorKeys({ step, edit, undo })

    return (
        <section
            aria-label={t("scoreEdit.title")}
            className="bg-background sticky bottom-2 z-10 space-y-2 rounded-lg border p-2 text-sm shadow-lg sm:p-3"
        >
            <div className="flex flex-wrap items-center gap-1">
                <Tool label={t("scoreEdit.previous")} disabled={selected !== undefined && stepFrom(score, selected, -1) === undefined} onClick={() => step(-1)}><ArrowLeft /></Tool>
                <Tool label={t("scoreEdit.next")} disabled={stepFrom(score, selected, 1) === undefined} onClick={() => step(1)}><ArrowRight /></Tool>
                {/* On a phone it takes a line of its own. */}
                <span className="order-last flex w-full flex-wrap items-baseline gap-x-3 px-1 sm:order-none sm:block sm:w-auto" aria-live="polite">
                    <Status info={info} />
                    <SaveState draft={draft} />
                </span>
                <Tool label={t("scoreEdit.undo")} disabled={!draft.canUndo} onClick={undo}><Undo2 /></Tool>
                <Button size="lg" className="ml-auto" onClick={onDone}>{t("scoreEdit.done")}</Button>
            </div>
            {info ? <NoteTools info={info} onEdit={edit} /> : <p className="text-muted-foreground px-1">{t(transposed ? "scoreEdit.hintWritten" : "scoreEdit.hint")}</p>}
        </section>
    )
}

const Status = ({ info }: { info: NoteInfo | undefined }) => {
    const { t } = useTranslation()
    if (!info) return null
    if (info.surplus === 0) return <span className="block">{t("scoreEdit.measure", { number: info.measureNumber })}</span>
    const text = info.surplus > 0 ? "scoreEdit.tooLong" : "scoreEdit.tooShort"
    return <span className="text-destructive block font-medium">{t(text, { number: info.measureNumber, amount: formatLength(Math.abs(info.surplus)) })}</span>
}

const SaveState = ({ draft: { state, retry } }: { draft: Props["draft"] }) => {
    const { t } = useTranslation()
    if (state === "unchanged") return null
    if (state !== "failed") return <span className="text-muted-foreground block text-xs">{t(state === "saving" ? "scoreEdit.saving" : "scoreEdit.saved")}</span>
    return (
        <span role="alert" className="text-destructive block text-xs">
            {t("scoreEdit.failed")}{" "}
            <button type="button" className="underline" onClick={retry}>{t("scoreEdit.retry")}</button>
        </span>
    )
}

const SIGNS: [Exclude<Sign, null>, string][] = [["flat", "♭"], ["natural", "♮"], ["sharp", "♯"]]

const NoteTools = ({ info, onEdit }: { info: NoteInfo; onEdit: (edit: Edit) => void }) => {
    const { t } = useTranslation()
    const kind = info.kind ?? 4
    return (
        <div className="flex flex-wrap gap-x-2 gap-y-2 sm:gap-x-4">
            <Group>
                <Tool label={t("scoreEdit.up")} disabled={info.rest} onClick={() => onEdit({ type: "move", steps: 1 })}><ArrowUp /></Tool>
                <Tool label={t("scoreEdit.down")} disabled={info.rest} onClick={() => onEdit({ type: "move", steps: -1 })}><ArrowDown /></Tool>
                {SIGNS.map(([sign, symbol]) => (
                    <Tool key={sign} label={t(`scoreEdit.${sign}`)} disabled={info.rest} pressed={info.sign === sign} onClick={() => onEdit({ type: "sign", sign: info.sign === sign ? null : sign })}>
                        <span className="text-xl leading-none">{symbol}</span>
                    </Tool>
                ))}
                <Tool label={t("scoreEdit.insert")} disabled={!info.kind || info.grace} onClick={() => onEdit({ type: "insert" })}><Plus /></Tool>
                <Tool label={t("scoreEdit.delete")} onClick={() => onEdit({ type: "delete" })}><Trash2 /></Tool>
            </Group>
            <Group label={t("scoreEdit.length")}>
                {KINDS.map((k) => (
                    <Tool key={k} label={t(`scoreEdit.length${k}`)} pressed={info.kind === k} onClick={() => onEdit({ type: "length", kind: k, dotted: info.dotted })}>
                        {k === 1 ? "1" : `1/${k}`}
                    </Tool>
                ))}
                <Tool label={t("scoreEdit.dot")} pressed={info.dotted} disabled={!info.kind} onClick={() => onEdit({ type: "length", kind, dotted: !info.dotted })}>
                    <span className="text-2xl leading-none">·</span>
                </Tool>
            </Group>
            <Group auto>
                <Tool wide label={t("scoreEdit.rest")} pressed={info.rest} disabled={info.grace} onClick={() => onEdit({ type: "rest" })}>{t("scoreEdit.rest")}</Tool>
                <Tool label={t("scoreEdit.tie")} pressed={info.tied} disabled={!info.canTie} onClick={() => onEdit({ type: "tie" })}>
                    <span className="-mt-2 text-xl leading-none">‿</span>
                </Tool>
            </Group>
            <Group auto label={t("scoreEdit.key")}>
                <Tool label={t("scoreEdit.keyLess")} disabled={info.key <= -7} onClick={() => onEdit({ type: "key", fifths: info.key - 1 })}><Minus /></Tool>
                <span className="min-w-16 text-center sm:min-w-24">
                    <span className="text-muted-foreground block text-xs">{t("scoreEdit.key")}</span>
                    {info.key === 0 ? t("scoreEdit.keyNone") : t(info.key > 0 ? "scoreEdit.keySharps" : "scoreEdit.keyFlats", { count: Math.abs(info.key) })}
                </span>
                <Tool label={t("scoreEdit.keyMore")} disabled={info.key >= 7} onClick={() => onEdit({ type: "key", fifths: info.key + 1 })}><Plus /></Tool>
            </Group>
        </div>
    )
}

const Group = ({ label, auto, children }: { label?: string; auto?: boolean; children: ReactNode }) => (
    <div role="group" aria-label={label} className={`flex items-center gap-1 sm:w-auto ${auto ? "" : "w-full"}`}>{children}</div>
)

type ToolProps = { label: string; pressed?: boolean; disabled?: boolean; wide?: boolean; onClick: () => void; children: ReactNode }

const Tool = ({ label, pressed, disabled, wide, onClick, children }: ToolProps) => (
    <Button
        size={wide ? "lg" : "icon-lg"}
        // Seven of them share a row on a phone.
        className={wide ? "px-2 sm:px-3" : "min-w-0 max-sm:min-w-9 max-sm:max-w-11 max-sm:flex-1 max-sm:px-0"}
        variant={pressed ? "default" : "outline"}
        title={label}
        aria-label={label}
        aria-pressed={pressed}
        disabled={disabled}
        onClick={onClick}
    >
        {children}
    </Button>
)

type Keys = { step: (direction: 1 | -1) => void; edit: (edit: Edit) => void; undo: () => void }

/** Arrow keys choose and move notes, as in notation programs. */
const useEditorKeys = ({ step, edit, undo }: Keys) => {
    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            const target = e.target as HTMLElement | null
            if (target?.closest("input, textarea, select, [role=dialog], [role=alertdialog]")) return
            const actions: Record<string, () => void> = {
                ArrowLeft: () => step(-1),
                ArrowRight: () => step(1),
                ArrowUp: () => edit({ type: "move", steps: 1 }),
                ArrowDown: () => edit({ type: "move", steps: -1 }),
                Delete: () => edit({ type: "delete" }),
            }
            const action = e.ctrlKey || e.metaKey ? (e.key === "z" ? undo : undefined) : actions[e.key]
            if (!action || e.altKey) return
            e.preventDefault()
            action()
        }
        window.addEventListener("keydown", onKey)
        return () => window.removeEventListener("keydown", onKey)
    }, [step, edit, undo])
}
