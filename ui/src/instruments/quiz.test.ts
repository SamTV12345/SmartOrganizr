import { describe, expect, it } from "vitest";
import { notesOf } from "./fingering";
import { findInstrument, INSTRUMENTS } from "./instruments";
import { isSharp } from "./noteNames";
import {
    defaultSettings,
    drawRound,
    emptyAnswer,
    halfKeysOf,
    isCorrect,
    quizNotes,
    tapKey,
    withFrom,
    withTo,
} from "./quiz";

const get = (id: string) => findInstrument(id)!;
const tap = (id: string, ...keys: string[]) => {
    const instrument = get(id);
    return keys.reduce(
        (answer, key) => tapKey(instrument, answer, instrument.keys.find((k) => k.id === key)!),
        emptyAnswer(instrument),
    );
};
/** Small deterministic generator, so a failure can be repeated. */
const seeded = (seed: number) => () => {
    seed = (seed * 16807) % 2147483647;
    return seed / 2147483647;
};

describe("isCorrect", () => {
    it("accepts the standard fingering in any order", () => {
        expect(isCorrect(get("trumpet"), 62, tap("trumpet", "3", "1"))).toBe(true);
    });

    it("accepts alternate fingerings", () => {
        expect(isCorrect(get("saxophone"), 70, tap("saxophone", "1", "bis"))).toBe(true);
        expect(isCorrect(get("saxophone"), 70, tap("saxophone", "1", "5"))).toBe(true);
    });

    it("rejects missing, additional and wrong keys", () => {
        expect(isCorrect(get("trumpet"), 62, "1")).toBe(false);
        expect(isCorrect(get("trumpet"), 62, "1 2 3")).toBe(false);
        expect(isCorrect(get("trumpet"), 62, "2")).toBe(false);
        expect(isCorrect(get("trumpet"), 62, "")).toBe(false);
    });

    it("treats every partial covering alike, but not as open or closed", () => {
        const rest = ["2", "3", "tfs", "4", "5", "6", "f"];
        // Listed as 1@0.25 (54) and 1@0.75 (56).
        expect(isCorrect(get("bassoon"), 54, tap("bassoon", "w", "1", "1", ...rest))).toBe(true);
        expect(isCorrect(get("bassoon"), 56, tap("bassoon", "w", "1", "1", "2", "3", "4", "5", "6", "gs"))).toBe(true);
        expect(isCorrect(get("bassoon"), 54, tap("bassoon", "w", "1", ...rest))).toBe(false);
        expect(isCorrect(get("bassoon"), 54, tap("bassoon", "w", ...rest))).toBe(false);
        expect(isCorrect(get("oboe"), 62, tap("oboe", "1", "1", "2", "3", "4", "5", "6"))).toBe(false);
    });

    it("accepts all open only where it is a fingering", () => {
        expect(isCorrect(get("trumpet"), 60, emptyAnswer(get("trumpet")))).toBe(true);
        expect(isCorrect(get("clarinet-boehm"), 67, "")).toBe(true);
        expect(isCorrect(get("clarinet-boehm"), 65, "")).toBe(false);
    });

    it("checks trombone positions with and without the F attachment", () => {
        expect(isCorrect(get("trombone"), 46, emptyAnswer(get("trombone")))).toBe(true);
        expect(isCorrect(get("trombone"), 48, tap("trombone", "p6"))).toBe(true);
        expect(isCorrect(get("trombone"), 48, tap("trombone", "V"))).toBe(true);
        expect(isCorrect(get("trombone"), 48, tap("trombone", "p5"))).toBe(false);
    });
});

describe("tapKey", () => {
    it("cycles open, down, half on holes that can be half covered", () => {
        expect(tap("oboe", "1")).toBe("1");
        expect(tap("oboe", "1", "1")).toBe("1@0.5");
        expect(tap("oboe", "1", "1", "1")).toBe("");
        expect(tap("oboe", "2", "2")).toBe("");
        expect(tap("trumpet", "1", "1")).toBe("");
    });

    it("offers half only for hole 1 of oboe and bassoon", () => {
        const half = INSTRUMENTS.filter((i) => halfKeysOf(i).size > 0).map((i) => [i.id, ...halfKeysOf(i)]);
        expect(half).toEqual([["oboe", "1"], ["bassoon", "1"]]);
    });

    it("keeps exactly one slide position", () => {
        expect(tap("trombone")).toBe("p1");
        expect(tap("trombone", "p4", "p6")).toBe("p6");
        expect(tap("trombone", "p6", "p6")).toBe("p6");
        expect(tap("trombone", "V", "p2")).toBe("V p2");
        expect(tap("trombone", "V", "p2", "V")).toBe("p2");
    });
});

describe("range", () => {
    it.each(INSTRUMENTS.map((i) => [i.id, i] as const))("has a playable beginner range for %s", (_id, instrument) => {
        const settings = defaultSettings(instrument);
        const all = notesOf(instrument);
        expect(all).toContain(settings.from);
        expect(all).toContain(settings.to);
        expect(settings.to - settings.from).toBeLessThan(all[all.length - 1] - all[0]);
        expect(quizNotes(instrument, settings).length).toBeGreaterThanOrEqual(7);
    });

    it("includes both ends and leaves accidentals out on request", () => {
        const range = { from: 60, to: 64 };
        expect(quizNotes(get("trumpet"), { ...range, accidentals: true })).toEqual([60, 61, 62, 63, 64]);
        expect(quizNotes(get("trumpet"), { ...range, accidentals: false })).toEqual([60, 62, 64]);
        expect(quizNotes(get("trumpet"), { from: 0, to: 55, accidentals: true })).toEqual([54, 55]);
    });

    it("never lets the ends cross", () => {
        const settings = { from: 60, to: 72, accidentals: false };
        expect(withFrom(settings, 74)).toMatchObject({ from: 74, to: 74 });
        expect(withFrom(settings, 62)).toMatchObject({ from: 62, to: 72 });
        expect(withTo(settings, 58)).toMatchObject({ from: 58, to: 58 });
        expect(withTo(settings, 70)).toMatchObject({ from: 60, to: 70 });
    });
});

describe("drawRound", () => {
    it("never asks the same note twice in a row", () => {
        for (let seed = 1; seed <= 200; seed++) {
            for (const notes of [[60, 62], [60, 62, 64]]) {
                const round = drawRound(notes, 10, seeded(seed));
                expect(round).toHaveLength(10);
                expect(round.every((note, i) => notes.includes(note) && note !== round[i - 1])).toBe(true);
            }
        }
    });

    it("asks every note once before repeating", () => {
        const notes = quizNotes(get("flute"), { from: 60, to: 84, accidentals: false });
        const round = drawRound(notes, 10, seeded(5));
        expect(new Set(round).size).toBe(10);
        expect(round.some(isSharp)).toBe(false);
        expect([...drawRound([60, 62, 64], 3, seeded(5))].sort()).toEqual([60, 62, 64]);
    });

    it("asks a single note once and ends without notes", () => {
        expect(drawRound([60], 1)).toEqual([60]);
        expect(drawRound([60], 10)).toEqual([60]);
        expect(drawRound([], 10)).toEqual([]);
    });
});
