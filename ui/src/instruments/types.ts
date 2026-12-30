/** Space separated key ids. "1@0.5" is a half-covered hole, "" means everything open. */
export type Fingering = string;

/** Written MIDI note -> fingerings, standard fingering first. */
export type FingeringTable = Record<number, Fingering[]>;

export type Label = { de: string; en: string };

export type InstrumentKey = {
    id: string;
    label: Label;
    /** Grid position in the schematic diagram. */
    col: number;
    row: number;
    /** Finger holes, valves and slide positions are round, levers are rectangular. */
    round?: boolean;
};

/** A trill that is not simply the difference between two regular fingerings. */
export type SpecialTrill = { from: number; interval: 1 | 2; hold: Fingering; move: string[] };

export type InstrumentGroup = "woodwind" | "brass";
export type InstrumentKind = "keys" | "valves" | "slide";

export type Instrument = {
    id: string;
    group: InstrumentGroup;
    kind: InstrumentKind;
    clef: "treble" | "bass";
    keys: InstrumentKey[];
    fingerings: FingeringTable;
    specialTrills: SpecialTrill[];
    /** Keys that cannot be trilled in isolation (register keys, bis key). */
    noTrillKeys: string[];
};
