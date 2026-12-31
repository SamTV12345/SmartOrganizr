import { useCallback, useMemo } from "react"
import type { Transposition } from "@/src/player/practice/tuning"
import { parsePartName } from "@/src/scoreSplit/partName"
import { NO_TRANSPOSITION, type ScoreTransposition } from "./transpose"
import { useSheetViews } from "./useSheetViews"

const WRITTEN_FOR: Record<string, Transposition> = { b: "bb", es: "eb", f: "f" }

/** "2. Klarinette in B" is written for a B flat instrument. */
export const writtenFor = (sheet: { partName?: string } | undefined): Transposition =>
    WRITTEN_FOR[(sheet?.partName && parsePartName(sheet.partName)?.pitch) || ""] ?? "concert"

export const asPrinted = (written: Transposition): ScoreTransposition => ({ ...NO_TRANSPOSITION, from: written, to: written })

/** The transposition of a sheet, the same on every device. Until one is chosen it is shown as printed. */
export const useScoreTransposition = (sheetKey: string | undefined, written: Transposition = "concert") => {
    const { views, change } = useSheetViews([sheetKey])
    const view = sheetKey ? views[sheetKey] : undefined
    const transposition = useMemo<ScoreTransposition>(
        () => (view ? { from: view.from, to: view.to, octave: view.octave } : asPrinted(written)),
        [view, written],
    )
    const setTransposition = useCallback(
        // Who transposes wants to see the result.
        (value: ScoreTransposition) => sheetKey && change(sheetKey, { ...value, readNotes: true }),
        [sheetKey, change],
    )
    return [transposition, setTransposition] as const
}
