import { describe, expect, it } from "vitest";
import { notesOf } from "./fingering";
import { isSharp, midiOf, noteName, toPitch, type Pitch } from "./noteNames";
import {
    between,
    buildScale,
    keyOf,
    keysOf,
    scaleFor,
    SCALE_TYPES,
    signatureNotes,
    soundingKey,
    spelledNotesOf,
    tonicName,
    transpose,
    writtenKey,
    type Direction,
    type Key,
    type ScaleType,
} from "./scales";
import { findTuning, TUNINGS } from "./tunings";

// Written by hand, independent of the implementation.
const MAJOR: [signature: number, scale: string][] = [
    [0, "c d e f g a h c"],
    [1, "g a h c d e fis g"],
    [2, "d e fis g a h cis d"],
    [3, "a h cis d e fis gis a"],
    [4, "e fis gis a h cis dis e"],
    [5, "h cis dis e fis gis ais h"],
    [6, "fis gis ais h cis dis eis fis"],
    [-1, "f g a b c d e f"],
    [-2, "b c d es f g a b"],
    [-3, "es f g as b c d es"],
    [-4, "as b c des es f g as"],
    [-5, "des es f ges as b c des"],
    [-6, "ges as b ces des es f ges"],
];
const MINOR: [signature: number, natural: string, harmonic: string, melodic: string][] = [
    [0, "a h c d e f g a", "a h c d e f gis a", "a h c d e fis gis a"],
    [1, "e fis g a h c d e", "e fis g a h c dis e", "e fis g a h cis dis e"],
    [2, "h cis d e fis g a h", "h cis d e fis g ais h", "h cis d e fis gis ais h"],
    [3, "fis gis a h cis d e fis", "fis gis a h cis d eis fis", "fis gis a h cis dis eis fis"],
    [4, "cis dis e fis gis a h cis", "cis dis e fis gis a his cis", "cis dis e fis gis ais his cis"],
    [5, "gis ais h cis dis e fis gis", "gis ais h cis dis e fisis gis", "gis ais h cis dis eis fisis gis"],
    [6, "dis eis fis gis ais h cis dis", "dis eis fis gis ais h cisis dis", "dis eis fis gis ais his cisis dis"],
    [-1, "d e f g a b c d", "d e f g a b cis d", "d e f g a h cis d"],
    [-2, "g a b c d es f g", "g a b c d es fis g", "g a b c d e fis g"],
    [-3, "c d es f g as b c", "c d es f g as h c", "c d es f g a h c"],
    [-4, "f g as b c des es f", "f g as b c des e f", "f g as b c d e f"],
    [-5, "b c des es f ges as b", "b c des es f ges a b", "b c des es f g a b"],
    [-6, "es f ges as b ces des es", "es f ges as b ces d es", "es f ges as b c d es"],
];

const tuningOf = (id: string) => findTuning(id).transposition;
/** Names without octave marks and in lower case. */
const names = (notes: Pitch[]) =>
    notes.map((p) => noteName(p, "de").toLowerCase().replace(/[¹²³⁴₁₂]/g, "")).join(" ");
const scaleOf = (key: Key, type: ScaleType, direction: Direction = "up") =>
    names(scaleFor(findTuning("flute").instrument, tuningOf("flute"), key, key, type, direction).slice(0, 8).map((n) => n.written));
const reversed = (scale: string) => scale.split(" ").reverse().join(" ");
/** Finds a pitch by its German name, e.g. "as¹". */
const pitch = (name: string): Pitch => {
    for (let step = 0; step < 63; step++) {
        for (let alter = -2; alter <= 2; alter++) if (noteName({ step, alter }, "de") === name) return { step, alter };
    }
    throw new Error(name);
};
const major = (signature: number): Key => ({ signature, minor: false });

describe("spelled note names", () => {
    it("uses the German names", () => {
        // Diatonic steps of c¹ to h¹ are 28 to 34.
        const row = (alter: number) => [28, 29, 30, 31, 32, 33, 34].map((step) => noteName({ step, alter }, "de"));
        expect(row(0)).toEqual(["c¹", "d¹", "e¹", "f¹", "g¹", "a¹", "h¹"]);
        expect(row(1)).toEqual(["cis¹", "dis¹", "eis¹", "fis¹", "gis¹", "ais¹", "his¹"]);
        expect(row(-1)).toEqual(["ces¹", "des¹", "es¹", "fes¹", "ges¹", "as¹", "b¹"]);
        expect(row(2)).toEqual(["cisis¹", "disis¹", "eisis¹", "fisis¹", "gisis¹", "aisis¹", "hisis¹"]);
        expect(row(-2)).toEqual(["ceses¹", "deses¹", "eses¹", "feses¹", "geses¹", "ases¹", "heses¹"]);
    });

    it("uses the English names", () => {
        expect(noteName({ step: 34, alter: -1 }, "en")).toBe("B♭4");
        expect(noteName({ step: 34, alter: 0 }, "en")).toBe("B4");
        expect(noteName({ step: 31, alter: 2 }, "en")).toBe("F♯♯4");
    });

    it("keeps the octave of the letter", () => {
        expect(midiOf(pitch("ces²"))).toBe(71);
        expect(midiOf(pitch("his¹"))).toBe(72);
        expect(noteName({ step: 13, alter: -1 }, "de")).toBe("B₁");
    });

    it("still accepts MIDI notes", () => {
        expect(noteName(68, "de")).toBe("gis¹ / as¹");
        expect(toPitch(68)).toEqual(pitch("gis¹"));
        expect([67, 68, 69].map(isSharp)).toEqual([false, true, false]);
        for (let midi = 12; midi < 120; midi++) expect(midiOf(toPitch(midi))).toBe(midi);
    });
});

describe("scales", () => {
    it.each(MAJOR)("major with signature %i: %s", (signature, scale) => {
        expect(scaleOf(major(signature), "major")).toBe(scale);
        expect(scaleOf(major(signature), "major", "down")).toBe(reversed(scale));
    });

    it.each(MINOR)("minor with signature %i: %s", (signature, natural, harmonic, melodic) => {
        const key = { signature, minor: true };
        expect(scaleOf(key, "minor")).toBe(natural);
        expect(scaleOf(key, "minor", "down")).toBe(reversed(natural));
        expect(scaleOf(key, "harmonicMinor")).toBe(harmonic);
        expect(scaleOf(key, "harmonicMinor", "down")).toBe(reversed(harmonic));
        expect(scaleOf(key, "melodicMinor")).toBe(melodic);
        expect(scaleOf(key, "melodicMinor", "down")).toBe(reversed(natural));
    });

    it("writes the chromatic scale with sharps upwards and flats downwards", () => {
        expect(names(buildScale(pitch("c¹"), "chromatic", "up"))).toBe("c cis d dis e f fis g gis a ais h c");
        expect(names(buildScale(pitch("c¹"), "chromatic", "down"))).toBe("c h b a as g ges f e es d des c");
        expect(names(buildScale(pitch("es¹"), "chromatic", "up"))).toBe("es e f fis g gis a ais h c cis d es");
        expect(names(buildScale(pitch("fis¹"), "chromatic", "down"))).toBe("fis f e es d des c h b a as g fis");
    });
});

describe("key signatures", () => {
    it("lists the accidentals in order", () => {
        expect(signatureNotes(major(0), "de")).toEqual([]);
        expect(signatureNotes(major(6), "de")).toEqual(["fis", "cis", "gis", "dis", "ais", "eis"]);
        expect(signatureNotes(major(-6), "de")).toEqual(["b", "es", "as", "des", "ges", "ces"]);
    });

    it("offers every key once, both spellings only at six accidentals", () => {
        const all = (minor: boolean) => keysOf(minor).map((k) => tonicName(k, "de")).join(" ");
        expect(all(false)).toBe("c des d es e f fis ges g as a b h");
        expect(all(true)).toBe("c cis d dis es e f fis g gis a b h");
    });

    it("respells the tonic when the parallel key would be unreadable", () => {
        expect(tonicName(keyOf(-5, true), "de")).toBe("cis"); // des-Moll
        expect(tonicName(keyOf(8, false), "de")).toBe("as"); // Gis-Dur
        expect(tonicName(keyOf(-3, true), "de")).toBe("es");
    });
});

const INTERVALS: Record<string, [semitones: number, writtenForConcertEs: string, accidentals: number]> = {
    flute: [0, "es", -3],
    piccolo: [12, "es", -3],
    oboe: [0, "es", -3],
    "clarinet-german-bb": [-2, "f", -1],
    "clarinet-german-a": [-3, "ges", -6],
    "clarinet-german-eb": [3, "c", 0],
    "clarinet-boehm-bb": [-2, "f", -1],
    "clarinet-boehm-a": [-3, "ges", -6],
    "clarinet-boehm-eb": [3, "c", 0],
    "saxophone-soprano": [-2, "f", -1],
    "saxophone-alto": [-9, "c", 0],
    "saxophone-tenor": [-14, "f", -1],
    "saxophone-baritone": [-21, "c", 0],
    bassoon: [0, "es", -3],
    trumpet: [-2, "f", -1],
    horn: [-7, "b", -2],
    "euphonium-treble": [-14, "f", -1],
    "euphonium-bass": [0, "es", -3],
    trombone: [0, "es", -3],
    "tuba-bb": [0, "es", -3],
    "tuba-eb": [0, "es", -3],
    "tuba-f": [0, "es", -3],
};

describe("transposition", () => {
    it("covers every tuning", () => {
        expect(TUNINGS.map((t) => t.id).sort()).toEqual(Object.keys(INTERVALS).sort());
    });

    it.each(Object.entries(INTERVALS))("%s", (id, [semitones, tonic, accidentals]) => {
        const { transposition, instrument } = findTuning(id);
        expect(midiOf(transpose(pitch("g¹"), transposition))).toBe(67 + semitones);

        const written = writtenKey(major(-3), transposition);
        expect(tonicName(written, "de")).toBe(tonic);
        expect(written.signature).toBe(accidentals);
        expect(soundingKey(written, transposition)).toEqual(major(-3));

        const range = notesOf(instrument);
        for (const type of SCALE_TYPES) {
            for (const sounding of keysOf(type !== "major" && type !== "chromatic")) {
                const key = writtenKey(sounding, transposition);
                const notes = scaleFor(instrument, transposition, key, sounding, type, "up");
                expect(notes.length).toBeGreaterThanOrEqual(8);
                for (const note of notes) {
                    expect(range).toContain(midiOf(note.written));
                    expect(midiOf(note.sounding) - midiOf(note.written)).toBe(semitones);
                }
                expect(tonicName(sounding, "de")).toBe(names([notes[0].sounding]));
                expect(tonicName(key, "de")).toBe(names([notes[0].written]));
            }
        }
    });

    it.each([
        ["trumpet", "saxophone-alto", "d¹", "a¹"],
        ["saxophone-alto", "trumpet", "a¹", "d¹"],
        ["trumpet", "horn", "c¹", "f¹"],
        ["clarinet-german-bb", "clarinet-german-a", "e¹", "f¹"],
        ["clarinet-german-a", "clarinet-german-bb", "c¹", "h"],
        ["flute", "clarinet-boehm-bb", "as¹", "b¹"],
        ["flute", "clarinet-boehm-eb", "es²", "c²"],
        ["flute", "piccolo", "g²", "g¹"],
        ["flute", "saxophone-tenor", "c¹", "d²"],
        ["flute", "saxophone-baritone", "c¹", "a²"],
        ["euphonium-bass", "euphonium-treble", "B", "c¹"],
        ["euphonium-treble", "euphonium-bass", "c¹", "B"],
        ["saxophone-tenor", "saxophone-alto", "g¹", "d¹"],
        ["tuba-bb", "saxophone-baritone", "Es", "c¹"],
        // gis + augmented fourth would be cisis
        ["clarinet-german-a", "saxophone-alto", "gis¹", "d²"],
    ])("%s to %s: %s becomes %s", (from, to, note, expected) => {
        const result = transpose(pitch(note), between(tuningOf(from), tuningOf(to)));
        expect(noteName(result, "de")).toBe(expected);
    });

    it("respells keys beyond six accidentals", () => {
        expect(tonicName(writtenKey(major(5), tuningOf("trumpet")), "de")).toBe("des");
        expect(tonicName(writtenKey(major(6), tuningOf("saxophone-alto")), "de")).toBe("es");
    });

    it("offers black keys in both spellings", () => {
        const notes = spelledNotesOf(findTuning("trumpet").instrument).map((p) => noteName(p, "de"));
        expect(notes.slice(0, 5)).toEqual(["fis", "ges", "g", "gis", "as"]);
    });
});
