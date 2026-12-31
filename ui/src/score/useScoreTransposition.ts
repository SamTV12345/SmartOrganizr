import { useCallback, useMemo, useState } from "react"
import type { Transposition } from "@/src/player/practice/tuning"
import { parsePartName } from "@/src/scoreSplit/partName"
import { NO_TRANSPOSITION, type ScoreTransposition } from "./transpose"

const storageKey = (sheetKey: string) => `smartorganizr.score.transposition.${sheetKey}`

/** What was chosen on this device, otherwise the sheet as printed. */
export const readTransposition = (sheetKey: string | undefined, written: Transposition): ScoreTransposition => {
    const asPrinted = { ...NO_TRANSPOSITION, from: written, to: written }
    try {
        const saved = sheetKey && window.localStorage.getItem(storageKey(sheetKey))
        return saved ? { ...asPrinted, ...JSON.parse(saved) } : asPrinted
    } catch {
        return asPrinted
    }
}

const WRITTEN_FOR: Record<string, Transposition> = { b: "bb", es: "eb", f: "f" }

/** "2. Klarinette in B" is written for a B flat instrument. */
export const writtenFor = (sheet: { partName?: string } | undefined): Transposition =>
    WRITTEN_FOR[(sheet?.partName && parsePartName(sheet.partName)?.pitch) || ""] ?? "concert"

/** The transposition of a sheet, remembered on this device. Until one is chosen it is shown as printed. */
export const useScoreTransposition = (sheetKey: string | undefined, written: Transposition = "concert") => {
    const [state, setState] = useState(() => ({ sheetKey, written, value: readTransposition(sheetKey, written) }))
    const current = useMemo(() => (state.sheetKey === sheetKey && state.written === written ? state.value : readTransposition(sheetKey, written)), [state, sheetKey, written])

    const change = useCallback(
        (value: ScoreTransposition) => {
            setState({ sheetKey, written, value })
            try {
                if (sheetKey) window.localStorage.setItem(storageKey(sheetKey), JSON.stringify(value))
            } catch {
                /* private mode: applies until the page is left */
            }
        },
        [sheetKey, written],
    )
    return [current, change] as const
}
