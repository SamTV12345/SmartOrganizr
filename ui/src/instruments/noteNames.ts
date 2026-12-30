/** A spelled note: `step` is the diatonic position (C0 = 0), `alter` -2 (double flat) to 2 (double sharp). */
export type Pitch = { step: number; alter: number };

const DE = ["c", "cis/des", "d", "dis/es", "e", "f", "fis/ges", "g", "gis/as", "a", "ais/b", "h"];
const EN = ["C", "C♯/D♭", "D", "D♯/E♭", "E", "F", "F♯/G♭", "G", "G♯/A♭", "A", "A♯/B♭", "B"];
const LETTERS_DE = ["c", "d", "e", "f", "g", "a", "h"];
const LETTERS_EN = ["C", "D", "E", "F", "G", "A", "B"];
const SUFFIX_DE = ["eses", "es", "", "is", "isis"];
const SUFFIX_EN = ["♭♭", "♭", "", "♯", "♯♯"];
const IRREGULAR_DE: Record<string, string> = { ees: "es", eeses: "eses", aes: "as", aeses: "ases", hes: "b" };
const SEMITONES = [0, 2, 4, 5, 7, 9, 11];
const SUPERSCRIPT = ["", "¹", "²", "³", "⁴", "⁵", "⁶"];
const SUBSCRIPT = ["", "₁", "₂", "₃"];

const letterOf = (step: number) => ((step % 7) + 7) % 7;
const octaveOf = (step: number) => Math.floor(step / 7);

export const midiOf = ({ step, alter }: Pitch) => (octaveOf(step) + 1) * 12 + SEMITONES[letterOf(step)] + alter;

/** Note name without octave: "as" (German) or "A♭" (English). */
export const pitchClassName = ({ step, alter }: Pitch, language: string): string => {
    const letter = letterOf(step);
    if (!language.startsWith("de")) return LETTERS_EN[letter] + SUFFIX_EN[alter + 2];
    const name = LETTERS_DE[letter] + SUFFIX_DE[alter + 2];
    return IRREGULAR_DE[name] ?? name;
};

const withOctave = (name: string, octave: number, language: string): string => {
    if (!language.startsWith("de")) return `${name}${octave}`;
    if (octave >= 3) return name + SUPERSCRIPT[octave - 3];
    return name.charAt(0).toUpperCase() + name.slice(1) + SUBSCRIPT[2 - octave];
};

/** 60 -> "c¹" (German octave names) or "C4" (English). A plain MIDI note gets both spellings, a pitch only its own. */
export const noteName = (note: number | Pitch, language: string): string => {
    if (typeof note !== "number") return withOctave(pitchClassName(note, language), octaveOf(note.step), language);
    const names = (language.startsWith("de") ? DE : EN)[note % 12].split("/");
    return names.map((name) => withOctave(name, Math.floor(note / 12) - 1, language)).join(" / ");
};

const STEP = [0, 0, 1, 1, 2, 3, 3, 4, 4, 5, 5, 6];

/** Sharp spelling of a MIDI note; a pitch is returned as it is. */
export const toPitch = (note: number | Pitch): Pitch => {
    if (typeof note !== "number") return note;
    const step = (Math.floor(note / 12) - 1) * 7 + STEP[note % 12];
    return { step, alter: note - midiOf({ step, alter: 0 }) };
};

/** Whether a MIDI note is a black key. */
export const isSharp = (midi: number) => toPitch(midi).alter !== 0;
