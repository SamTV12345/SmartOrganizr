import { notesOf } from "./fingering";
import { midiOf, pitchClassName, toPitch, type Pitch } from "./noteNames";
import type { Instrument } from "./types";

/** Interval from the written to the sounding note, in semitones and diatonic steps. */
export type Transposition = { semitones: number; steps: number };

/** `signature` counts sharps (positive) or flats (negative). */
export type Key = { signature: number; minor: boolean };

export const SCALE_TYPES = ["major", "minor", "harmonicMinor", "melodicMinor", "chromatic"] as const;
export type ScaleType = (typeof SCALE_TYPES)[number];
export type Direction = "up" | "down";

const MAJOR = [0, 2, 4, 5, 7, 9, 11];
const NATURAL_MINOR = [0, 2, 3, 5, 7, 8, 10];
const HARMONIC_MINOR = [0, 2, 3, 5, 7, 8, 11];
const MELODIC_MINOR = [0, 2, 3, 5, 7, 9, 11];

export const isMinor = (type: ScaleType) => type !== "major" && type !== "chromatic";

/** More than six accidentals are respelled: Cis-Dur becomes Des-Dur, Fis and Ges both stay. */
const normalize = (signature: number) => {
    if (signature > 6) return signature - 12;
    if (signature < -6) return signature + 12;
    return signature;
};

// Tonics are positions on the line of fifths: ... -2 = b, -1 = f, 0 = c, 1 = g ...
const fifthToPitch = (position: number): Pitch => ({
    step: (((position * 4) % 7) + 7) % 7,
    alter: Math.floor((position + 1) / 7),
});

export const keyOf = (tonic: number, minor: boolean): Key => ({
    signature: normalize(tonic - (minor ? 3 : 0)),
    minor,
});
export const tonicOf = ({ signature, minor }: Key) => signature + (minor ? 3 : 0);

/** All keys with at most six accidentals, ordered chromatically from c. */
export const keysOf = (minor: boolean): Key[] =>
    Array.from({ length: 13 }, (_, i) => ({ signature: i - 6, minor })).sort((a, b) => {
        const [p, q] = [fifthToPitch(tonicOf(a)), fifthToPitch(tonicOf(b))];
        return midiOf(p) - midiOf(q) || p.step - q.step;
    });

export const tonicName = (key: Key, language: string) => pitchClassName(fifthToPitch(tonicOf(key)), language);

/** Names of the accidentals in the key signature, in the order they are written. */
export const signatureNotes = ({ signature }: Key, language: string): string[] =>
    Array.from({ length: Math.abs(signature) }, (_, i) =>
        pitchClassName(fifthToPitch(signature > 0 ? 6 + i : -2 - i), language),
    );

const shiftKey = (key: Key, { semitones, steps }: Transposition, sign: 1 | -1): Key => ({
    ...key,
    signature: normalize(key.signature + sign * (semitones * 7 - steps * 12)),
});
export const soundingKey = (written: Key, transposition: Transposition) => shiftKey(written, transposition, 1);
export const writtenKey = (sounding: Key, transposition: Transposition) => shiftKey(sounding, transposition, -1);

/** The transposition that turns a note written for `from` into the one written for `to`. */
export const between = (from: Transposition, to: Transposition): Transposition => ({
    semitones: from.semitones - to.semitones,
    steps: from.steps - to.steps,
});

export const transpose = (pitch: Pitch, { semitones, steps }: Transposition): Pitch => {
    const midi = midiOf(pitch) + semitones;
    const step = pitch.step + steps;
    const alter = midi - midiOf({ step, alter: 0 });
    // A double accidental helps nobody without a key around it.
    return Math.abs(alter) > 1 ? toPitch(midi) : { step, alter };
};

const semitonesOf = (type: ScaleType, direction: Direction) => {
    if (type === "major") return MAJOR;
    if (type === "harmonicMinor") return HARMONIC_MINOR;
    return type === "melodicMinor" && direction === "up" ? MELODIC_MINOR : NATURAL_MINOR;
};

/** The spelled scale from `tonic` over whole octaves, both tonics included. */
export const buildScale = (tonic: Pitch, type: ScaleType, direction: Direction, octaves = 1): Pitch[] => {
    const octaveAt = (octave: number): Pitch[] => {
        const start = { ...tonic, step: tonic.step + 7 * octave };
        const midi = midiOf(start);
        if (type === "chromatic") {
            // Sharps on the way up, flats on the way down; only the tonic keeps its own spelling.
            const others = Array.from({ length: 11 }, (_, i): Pitch => {
                const sharp = toPitch(midi + i + 1);
                return direction === "down" && sharp.alter === 1 ? { step: sharp.step + 1, alter: -1 } : sharp;
            });
            return [start, ...others];
        }
        return semitonesOf(type, direction).map((semitones, degree) => {
            const step = start.step + degree;
            return { step, alter: midi + semitones - midiOf({ step, alter: 0 }) };
        });
    };
    const notes = Array.from({ length: octaves }, (_, octave) => octaveAt(octave)).flat();
    notes.push({ ...tonic, step: tonic.step + 7 * octaves });
    return direction === "down" ? notes.reverse() : notes;
};

/** The lowest tonic of `key` that is not below `midi`. */
const tonicFrom = (key: Key, midi: number): Pitch => {
    const tonic = fifthToPitch(tonicOf(key));
    return { ...tonic, step: tonic.step + 7 * Math.ceil((midi - midiOf(tonic)) / 12) };
};

export type ScaleNote = { written: Pitch; sounding: Pitch };

/** As many whole octaves of the written key as the fingering chart covers, with the sounding pitch of each note. */
export const scaleFor = (
    instrument: Instrument,
    transposition: Transposition,
    written: Key,
    soundingKey: Key,
    type: ScaleType,
    direction: Direction,
): ScaleNote[] => {
    const range = notesOf(instrument);
    const tonic = tonicFrom(written, range[0]);
    const octaves = Math.floor((range[range.length - 1] - midiOf(tonic)) / 12);
    const sounding = tonicFrom(soundingKey, midiOf(tonic) + transposition.semitones);
    const soundingScale = buildScale(sounding, type, direction, octaves);
    return buildScale(tonic, type, direction, octaves).map((pitch, i) => ({
        written: pitch,
        sounding: soundingScale[i],
    }));
};

/** Every note of the instrument's range, black keys in both spellings. */
export const spelledNotesOf = (instrument: Instrument): Pitch[] =>
    notesOf(instrument).flatMap((midi) => {
        const pitch = toPitch(midi);
        return pitch.alter === 0 ? [pitch] : [pitch, { step: pitch.step + 1, alter: -1 }];
    });
