import type { FingeringTable } from "./types";

type Combo = { keys: string; drop: number };

export const THREE_VALVES: Combo[] = [
    { keys: "", drop: 0 },
    { keys: "2", drop: 1 },
    { keys: "1", drop: 2 },
    { keys: "1 2", drop: 3 },
    { keys: "2 3", drop: 4 },
    { keys: "1 3", drop: 5 },
    { keys: "1 2 3", drop: 6 },
];

/** The fourth valve lowers by a fourth: in tune instead of 1-3, and it closes the gap above the pedal notes. */
export const FOUR_VALVES: Combo[] = [
    { keys: "4", drop: 5 },
    { keys: "2 4", drop: 6 },
    ...THREE_VALVES,
    { keys: "1 4", drop: 7 },
    { keys: "1 2 4", drop: 8 },
    { keys: "2 3 4", drop: 9 },
    { keys: "1 3 4", drop: 10 },
    { keys: "1 2 3 4", drop: 11 },
];

export const SLIDE: Combo[] = [1, 2, 3, 4, 5, 6, 7].map((p) => ({ keys: `p${p}`, drop: p - 1 }));

/** Open harmonics 2, 3, 4, 5, 6 and 8 above `second`; the flat 7th is not a usable open note. */
export const harmonics = (second: number) => [0, 7, 12, 16, 19, 24].map((offset) => second + offset);

/**
 * Every note is an open harmonic lowered by a valve combination or slide
 * position. The shortest tubing is the standard fingering.
 */
export const brassTable = (open: number[], combos: Combo[], low: number, high: number): FingeringTable => {
    const table: FingeringTable = {};
    for (let note = low; note <= high; note++) {
        const hits = combos
            .filter((combo) => open.includes(note + combo.drop))
            .sort((a, b) => a.drop - b.drop)
            .map((combo) => combo.keys);
        if (hits.length > 0) table[note] = hits;
    }
    return table;
};

/** F/B♭ double horn, written in F: F side up to g¹, B♭ side (thumb valve) from gis¹. */
export const doubleHornTable = (low: number, high: number): FingeringTable => {
    const F_SIDE = [48, 55, 60, 64, 67, 72, 74, 76, 79];
    // The b♭ side sounds a fourth higher. a¹ (5th harmonic) stays an alternate.
    const B_SIDE = [53, 60, 65, 72, 77, 79, 81, 84];
    const f = brassTable(F_SIDE, THREE_VALVES, low, high);
    const b = brassTable(B_SIDE, THREE_VALVES, low, high);
    const table: FingeringTable = {};
    for (let note = low; note <= high; note++) {
        const fSide = f[note] ?? [];
        const bSide = (b[note] ?? []).map((keys) => `T ${keys}`.trim());
        const best = [fSide.slice(0, 1), bSide.slice(0, 1)];
        const all = (note >= 68 ? best.reverse() : best).flat();
        if (all.length > 0) table[note] = all;
    }
    return table;
};
