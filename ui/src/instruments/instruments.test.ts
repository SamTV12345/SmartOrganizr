import { describe, expect, it } from "vitest";
import { notesOf, parseFingering, trillFor, trillsOf } from "./fingering";
import { findInstrument, INSTRUMENTS } from "./instruments";
import { noteName } from "./noteNames";

const get = (id: string) => findInstrument(id)!;
const primary = (id: string, note: number) => [...parseFingering(get(id).fingerings[note][0]).keys()].sort().join(" ");

describe.each(INSTRUMENTS.map((i) => [i.id, i] as const))("%s", (_id, instrument) => {
    const known = new Set(instrument.keys.map((k) => k.id));

    it("covers its range chromatically", () => {
        const notes = notesOf(instrument);
        expect(notes).toEqual(notes.map((_, i) => notes[0] + i));
    });

    it("only references keys that are drawn", () => {
        const used = [
            ...Object.values(instrument.fingerings).flat(),
            ...instrument.specialTrills
                .filter((t) => instrument.fingerings[t.from] && instrument.fingerings[t.from + t.interval])
                .flatMap((t) => [t.hold, t.move.join(" ")]),
        ].flatMap((f) => [...parseFingering(f).keys()]);
        expect(used.filter((id) => !known.has(id))).toEqual([]);
    });

    it("draws every key in its own place", () => {
        expect(new Set(instrument.keys.map((k) => `${k.col}/${k.row}`)).size).toBe(instrument.keys.length);
        expect(known.size).toBe(instrument.keys.length);
    });

    it("lists no fingering twice for a note", () => {
        for (const all of Object.values(instrument.fingerings)) expect(new Set(all).size).toBe(all.length);
    });

    it("has a semitone and a whole tone trill for every note", () => {
        const count = notesOf(instrument).length;
        expect(trillsOf(instrument, 1)).toHaveLength(count - 1);
        expect(trillsOf(instrument, 2)).toHaveLength(count - 2);
    });

    it("has no special trill that holds and moves the same key", () => {
        for (const t of instrument.specialTrills) {
            const hold = parseFingering(t.hold);
            expect(t.move.filter((id) => hold.has(id))).toEqual([]);
        }
    });
});

describe("brass fingerings", () => {
    it("matches the published trumpet chart", () => {
        const chart = [
            "1 2 3", "1 3", "2 3", "1 2", "1", "2", "", "1 2 3", "1 3", "2 3", "1 2", "1", "2", "",
            "2 3", "1 2", "1", "2", "", "1 2", "1", "2", "", "1", "2", "", "2 3", "1 2", "1", "2", "",
        ];
        expect(notesOf(get("trumpet")).map((n) => primary("trumpet", n))).toEqual(chart);
    });

    it("matches the published trombone positions", () => {
        const positions = notesOf(get("trombone")).map((n) => Number(primary("trombone", n).slice(1)));
        expect(positions).toEqual([
            7, 6, 5, 4, 3, 2, 1, 7, 6, 5, 4, 3, 2, 1, 5, 4, 3, 2, 1, 4, 3, 2, 1, 3, 2, 1, 3, 2, 3, 2, 1,
        ]);
    });

    it("switches the double horn to the B flat side at gis1", () => {
        expect(primary("horn", 67)).toBe("");
        expect(primary("horn", 68)).toBe("2 3 T");
        expect(primary("horn", 77)).toBe("T");
    });
});

describe("trills", () => {
    it.each([
        // instrument, from, interval, hold, move
        ["flute", 67, 2, "T 1 2 eb", "3"],
        ["flute", 64, 1, "T 1 2 3 eb 4", "5"],
        ["flute", 70, 1, "T 1 eb", "4"],
        ["clarinet-boehm", 69, 2, "a", "s1"],
        ["clarinet-boehm", 57, 1, "T 1 2 3 4", "5"],
        ["saxophone", 69, 1, "1 2", "sb"],
        ["saxophone", 71, 1, "1", "sc"],
        ["trumpet", 67, 1, "", "2 3"],
        ["euphonium-treble", 65, 2, "", "1"],
    ] as const)("%s %i +%i", (id, from, interval, hold, move) => {
        const trill = trillFor(get(id), from, interval)!;
        expect(trill.kind).toBe("trill");
        expect(new Set(trill.hold.split(" "))).toEqual(new Set(hold.split(" ")));
        expect(trill.move.join(" ")).toBe(move);
    });

    it("falls back to the regular fingerings when no key can simply be added", () => {
        expect(trillFor(get("trumpet"), 74, 1)).toMatchObject({ kind: "change", lower: "1", upper: "2" });
        expect(trillFor(get("trombone"), 45, 1)).toMatchObject({ kind: "change", lower: "p2", upper: "p1" });
    });

    it("marks horn notes with one shared fingering as lip trills", () => {
        expect(trillFor(get("horn"), 77, 2)).toMatchObject({ kind: "lip", hold: "T" });
    });

    it("returns nothing beyond the range", () => {
        expect(trillFor(get("trumpet"), 84, 1)).toBeUndefined();
    });

    it("never asks for the bis, octave or register key alone", () => {
        for (const instrument of INSTRUMENTS) {
            for (const trill of [...trillsOf(instrument, 1), ...trillsOf(instrument, 2)]) {
                expect(trill.move.filter((id) => instrument.noTrillKeys.includes(id))).toEqual([]);
            }
        }
    });
});

describe("noteName", () => {
    it("uses German names with b and h", () => {
        expect(noteName(60, "de")).toBe("c¹");
        expect(noteName(70, "de")).toBe("ais¹ / b¹");
        expect(noteName(47, "de")).toBe("H");
        expect(noteName(34, "de")).toBe("Ais₁ / B₁");
        expect(noteName(70, "en")).toBe("A♯4 / B♭4");
    });
});
