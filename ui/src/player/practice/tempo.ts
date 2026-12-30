export interface Tempo {
    bpm: number
    beatsPerBar: number
}

export const MIN_BPM = 30
export const MAX_BPM = 250
export const MAX_BEATS = 12
export const DEFAULT_TEMPO: Tempo = { bpm: 100, beatsPerBar: 4 }

export const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, Math.round(value)))
export const clampBpm = (bpm: number) => clamp(bpm, MIN_BPM, MAX_BPM)
export const clampBeats = (beats: number) => clamp(beats, 1, MAX_BEATS)

const MAX_TAPS = 6
/** A longer pause starts a new measurement; 30 bpm means 2 s between taps. */
const MAX_TAP_GAP_MS = 2400

/** Adds a tap (timestamp in ms) to the current series. */
export const addTap = (taps: number[], now: number): number[] => {
    const last = taps[taps.length - 1]
    if (last === undefined || now - last > MAX_TAP_GAP_MS || now <= last) return [now]
    return [...taps, now].slice(-MAX_TAPS)
}

/** Average tempo of a tap series; undefined until there are two taps. */
export const tapBpm = (taps: number[]): number | undefined => {
    if (taps.length < 2) return undefined
    const interval = (taps[taps.length - 1] - taps[0]) / (taps.length - 1)
    return clampBpm(60000 / interval)
}
