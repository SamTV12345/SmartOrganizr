import { formatFingering, notesOf, parseFingering } from "./fingering";
import { isSharp } from "./noteNames";
import type { Fingering, Instrument, InstrumentKey } from "./types";

export type QuizSettings = { from: number; to: number; accidentals: boolean };

export const ROUND_LENGTH = 10;

/** Written range a beginner learns first. Brass: one octave from the second harmonic. */
const BEGINNER_RANGE: Record<string, [from: number, to: number]> = {
    flute: [62, 79],
    piccolo: [62, 79],
    oboe: [62, 79],
    "clarinet-german": [52, 69],
    "clarinet-boehm": [52, 69],
    saxophone: [62, 79],
    bassoon: [41, 60],
    trumpet: [60, 72],
    horn: [60, 72],
    "euphonium-treble": [60, 72],
    "euphonium-bass": [46, 58],
    trombone: [46, 58],
    "tuba-bb": [34, 46],
    "tuba-eb": [39, 51],
    "tuba-f": [41, 53],
};

export const defaultSettings = (instrument: Instrument): QuizSettings => {
    const notes = notesOf(instrument);
    const [from, to] = BEGINNER_RANGE[instrument.id] ?? [notes[0], notes[notes.length - 1]];
    return { from, to, accidentals: false };
};

/** Moves one end of the range; the other end follows when they would cross. */
export const withFrom = (settings: QuizSettings, from: number): QuizSettings => ({
    ...settings,
    from,
    to: Math.max(from, settings.to),
});
export const withTo = (settings: QuizSettings, to: number): QuizSettings => ({
    ...settings,
    to,
    from: Math.min(to, settings.from),
});

/** Notes that can be asked, both ends included. */
export const quizNotes = (instrument: Instrument, { from, to, accidentals }: QuizSettings): number[] =>
    notesOf(instrument).filter((note) => note >= from && note <= to && (accidentals || !isSharp(note)));

const shuffle = (notes: number[], random: () => number): number[] => {
    const result = [...notes];
    for (let i = result.length - 1; i > 0; i--) {
        const j = Math.floor(random() * (i + 1));
        [result[i], result[j]] = [result[j], result[i]];
    }
    return result;
};

/**
 * Draws `length` notes. Every note comes up once before any is repeated, and
 * never twice in a row. `notes` needs at least two entries to fill more than one question.
 */
export const drawRound = (notes: number[], length: number, random: () => number = Math.random): number[] => {
    const round: number[] = [];
    while (round.length < length && (notes.length > 1 || round.length < notes.length)) {
        const next = shuffle(notes, random);
        if (next[0] === round[round.length - 1]) next.push(next.shift()!);
        round.push(...next);
    }
    return round.slice(0, length);
};

/** Keys that some fingering of this instrument covers only partly. */
export const halfKeysOf = (instrument: Instrument): Set<string> =>
    new Set(
        Object.values(instrument.fingerings)
            .flat()
            .flatMap((fingering) => [...parseFingering(fingering)])
            .filter(([, amount]) => amount < 1)
            .map(([id]) => id),
    );

const isPosition = (instrument: Instrument, key: InstrumentKey) => instrument.kind === "slide" && !!key.round;

/** Nothing pressed; a slide always is in some position, so it starts closed. */
export const emptyAnswer = (instrument: Instrument): Fingering =>
    instrument.keys.find((key) => isPosition(instrument, key))?.id ?? "";

/** Tapping a key: open -> down -> half (where the instrument knows it) -> open. A slide position replaces the others. */
export const tapKey = (instrument: Instrument, answer: Fingering, key: InstrumentKey): Fingering => {
    const pressed = parseFingering(answer);
    if (isPosition(instrument, key)) {
        for (const other of instrument.keys) if (isPosition(instrument, other)) pressed.delete(other.id);
        pressed.set(key.id, 1);
        return formatFingering(pressed);
    }
    const amount = pressed.get(key.id);
    if (!amount) pressed.set(key.id, 1);
    else if (amount === 1 && halfKeysOf(instrument).has(key.id)) pressed.set(key.id, 0.5);
    else pressed.delete(key.id);
    return formatFingering(pressed);
};

/** Order does not matter and every partial covering counts the same. */
const normalize = (fingering: Fingering) =>
    [...parseFingering(fingering)]
        .map(([id, amount]) => (amount < 1 ? `${id}@half` : id))
        .sort()
        .join(" ");

/** Any fingering listed for the note is right, alternates included. */
export const isCorrect = (instrument: Instrument, note: number, answer: Fingering): boolean =>
    instrument.fingerings[note].some((fingering) => normalize(fingering) === normalize(answer));
