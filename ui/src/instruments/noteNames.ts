const DE = ["c", "cis/des", "d", "dis/es", "e", "f", "fis/ges", "g", "gis/as", "a", "ais/b", "h"];
const EN = ["C", "C♯/D♭", "D", "D♯/E♭", "E", "F", "F♯/G♭", "G", "G♯/A♭", "A", "A♯/B♭", "B"];
const SUPERSCRIPT = ["", "¹", "²", "³", "⁴", "⁵"];
const SUBSCRIPT = ["", "₁", "₂"];

/** 60 -> "c¹" (German octave names) or "C4" (English). */
export const noteName = (midi: number, language: string): string => {
    const octave = Math.floor(midi / 12) - 1;
    const pitch = midi % 12;
    if (!language.startsWith("de")) {
        return EN[pitch].split("/").map((n) => `${n}${octave}`).join(" / ");
    }
    return DE[pitch]
        .split("/")
        .map((name) => {
            if (octave >= 3) return name + SUPERSCRIPT[octave - 3];
            return name.charAt(0).toUpperCase() + name.slice(1) + SUBSCRIPT[2 - octave];
        })
        .join(" / ");
};

const STEP = [0, 0, 1, 1, 2, 3, 3, 4, 4, 5, 5, 6];

/** Diatonic position (C0 = 0) for the sharp spelling of a note. */
export const staffStep = (midi: number) => (Math.floor(midi / 12) - 1) * 7 + STEP[midi % 12];
export const isSharp = (midi: number) => [1, 3, 6, 8, 10].includes(midi % 12);
