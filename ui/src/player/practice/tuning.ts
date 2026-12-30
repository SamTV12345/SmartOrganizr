import { clamp } from "./tempo"

export const MIN_A4 = 415
export const MAX_A4 = 466
export const DEFAULT_A4 = 442
export const clampA4 = (hz: number) => clamp(hz, MIN_A4, MAX_A4)

/** Semitones from the sounding to the written note: B trumpet, E flat alto saxophone, F horn. */
export const TRANSPOSITIONS = { concert: 0, bb: 2, eb: 9, f: 7 } as const
export type Transposition = keyof typeof TRANSPOSITIONS

export interface Pitch {
    /** Nearest note in equal temperament, written for the chosen transposition. */
    midi: number
    /** Deviation from that note, -50..50. */
    cents: number
}

export const toPitch = (hz: number, a4: number, transposition: Transposition = "concert"): Pitch => {
    const exact = 69 + 12 * Math.log2(hz / a4)
    const midi = Math.round(exact)
    return { midi: midi + TRANSPOSITIONS[transposition], cents: (exact - midi) * 100 }
}

export const median = (values: number[]) => [...values].sort((a, b) => a - b)[Math.floor(values.length / 2)]
