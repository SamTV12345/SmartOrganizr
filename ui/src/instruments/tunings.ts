import { findInstrument } from "./instruments";
import type { Transposition } from "./scales";
import type { Instrument } from "./types";

/** An instrument in a concrete tuning; several tunings share one fingering chart. */
export type Tuning = { id: string; instrument: Instrument; transposition: Transposition };

const tuning = (id: string, semitones = 0, steps = 0, instrumentId = id): Tuning => {
    const instrument = findInstrument(instrumentId);
    if (!instrument) throw new Error(`Unknown instrument ${instrumentId}`);
    return { id, instrument, transposition: { semitones, steps } };
};

export const TUNINGS: Tuning[] = [
    tuning("flute"),
    tuning("piccolo", 12, 7),
    tuning("oboe"),
    tuning("clarinet-german-bb", -2, -1, "clarinet-german"),
    tuning("clarinet-german-a", -3, -2, "clarinet-german"),
    tuning("clarinet-german-eb", 3, 2, "clarinet-german"),
    tuning("clarinet-boehm-bb", -2, -1, "clarinet-boehm"),
    tuning("clarinet-boehm-a", -3, -2, "clarinet-boehm"),
    tuning("clarinet-boehm-eb", 3, 2, "clarinet-boehm"),
    tuning("saxophone-soprano", -2, -1, "saxophone"),
    tuning("saxophone-alto", -9, -5, "saxophone"),
    tuning("saxophone-tenor", -14, -8, "saxophone"),
    tuning("saxophone-baritone", -21, -12, "saxophone"),
    tuning("bassoon"),
    tuning("trumpet", -2, -1),
    tuning("horn", -7, -4),
    tuning("euphonium-treble", -14, -8),
    tuning("euphonium-bass"),
    tuning("trombone"),
    tuning("tuba-bb"),
    tuning("tuba-eb"),
    tuning("tuba-f"),
];

export const findTuning = (id: string) => TUNINGS.find((t) => t.id === id)!;
