import { brassTable, doubleHornTable, FOUR_VALVES, harmonics, SLIDE, THREE_VALVES } from "./brass";
import { CLARINET_FINGERINGS, FLUTE_FINGERINGS, SAXOPHONE_FINGERINGS } from "./openFingerings";
import { BASSOON_FINGERINGS, GERMAN_CLARINET_FINGERINGS, OBOE_FINGERINGS } from "./reeds";
import { BASSOON_TRILLS, BOEHM_CLARINET_TRILLS, FLUTE_TRILLS, SAXOPHONE_TRILLS } from "./specialTrills";
import type { FingeringTable, Instrument, InstrumentKey } from "./types";

const key = (id: string, col: number, row: number, de: string, en = de): InstrumentKey => ({
    id,
    col,
    row,
    label: { de, en },
});
const hole = (id: string, col: number, row: number, label = id): InstrumentKey => ({
    ...key(id, col, row, label),
    round: true,
});

/** 1-3 left hand, 4-6 right hand. */
const fingers = [hole("1", 1, 0), hole("2", 1, 1), hole("3", 1, 2), hole("4", 1, 4), hole("5", 1, 5), hole("6", 1, 6)];

const fluteKeys = [
    key("T", 0, 0, "D", "Th"),
    key("Tb", 0, 1, "D-B", "Th-B♭"),
    ...fingers,
    key("gs", 2, 2, "Gis", "G♯"),
    key("t1", 0, 4, "Tr 1"),
    key("t2", 0, 5, "Tr 2"),
    key("eb", 2, 6, "Es", "E♭"),
];

const boehmClarinetKeys = [
    key("R", 0, 0, "Üb", "Reg"),
    key("T", 0, 1, "D", "Th"),
    key("gs", 2, 0, "Gis", "G♯"),
    key("a", 2, 1, "A"),
    ...fingers,
    key("esl", 0, 2, "Es", "E♭"),
    key("cs", 2, 2, "Cis", "C♯"),
    key("el", 0, 5, "E li", "E lh"),
    key("fl", 0, 6, "F li", "F lh"),
    key("fsl", 0, 7, "Fis li", "F♯ lh"),
    key("s1", 3, 2, "S 1"),
    key("s2", 3, 3, "S 2"),
    key("s3", 3, 4, "S 3"),
    key("s4", 3, 5, "S 4"),
    key("b", 2, 4, "B", "B♭"),
    key("as", 2, 6, "As", "A♭"),
    key("fs", 3, 6, "Fis", "F♯"),
    key("f", 2, 7, "F"),
    key("e", 3, 7, "E"),
];

const germanClarinetKeys = [
    key("R", 0, 0, "Üb", "Reg"),
    key("T", 0, 1, "D", "Th"),
    key("gs", 2, 0, "Gis", "G♯"),
    key("a", 2, 1, "A"),
    ...fingers,
    key("es", 0, 2, "Es", "E♭"),
    key("cs", 2, 2, "Cis", "C♯"),
    key("el", 0, 6, "E"),
    key("fsl", 0, 7, "Fis", "F♯"),
    key("s4", 2, 3, "S-Es", "S-E♭"),
    key("s3", 2, 4, "S-F"),
    key("b", 2, 5, "B", "B♭"),
    key("as", 2, 6, "As", "A♭"),
    key("f", 2, 7, "F"),
];

const oboeKeys = [
    key("O1", 0, 0, "Okt 1", "Oct 1"),
    key("O2", 0, 1, "Okt 2", "Oct 2"),
    ...fingers,
    key("gs", 2, 2, "Gis", "G♯"),
    key("fl", 0, 3, "F li", "F lh"),
    key("h", 0, 4, "H", "B"),
    key("bb", 0, 5, "B", "B♭"),
    key("f", 2, 5, "F"),
    key("es", 2, 6, "Es", "E♭"),
    key("c", 2, 7, "C"),
    key("cs", 1, 7, "Cis", "C♯"),
];

const bassoonKeys = [
    key("w", 0, 0, "Piano", "Whisp"),
    key("tcs", 0, 1, "D-Cis", "Th C♯"),
    key("td", 0, 2, "D-D", "Th D"),
    key("tc", 0, 3, "D-C", "Th C"),
    key("th", 0, 4, "D-H", "Th B"),
    key("tbb", 0, 5, "D-B", "Th B♭"),
    ...fingers.map((k) => ({ ...k, col: 2 })),
    key("cs", 3, 2, "Cis", "C♯"),
    key("es", 3, 3, "Es", "E♭"),
    key("tb", 1, 4, "D-B", "Th B♭"),
    key("te", 1, 5, "D-E", "Th E"),
    key("tfs", 1, 6, "D-Fis", "Th F♯"),
    key("tgs", 1, 7, "D-Gis", "Th G♯"),
    key("b", 3, 4, "B", "B♭"),
    key("gs", 3, 5, "Gis", "G♯"),
    key("f", 3, 6, "F"),
    key("fs", 3, 7, "Fis", "F♯"),
];

const saxophoneKeys = [
    key("O", 0, 0, "Okt", "Oct"),
    key("ff", 0, 1, "F vorn", "Front F"),
    ...fingers,
    key("bis", 0, 2, "Bis"),
    key("pf", 2, 0, "Hf F", "Palm F"),
    key("pd", 2, 1, "Hf D", "Palm D"),
    key("pes", 2, 2, "Hf Es", "Palm E♭"),
    key("gs", 3, 0, "Gis", "G♯"),
    key("cs", 3, 1, "Cis", "C♯"),
    key("h", 3, 2, "H", "B"),
    key("bb", 3, 3, "B", "B♭"),
    key("se", 0, 3, "S-E"),
    key("sc", 0, 4, "S-C"),
    key("sb", 0, 5, "S-B", "S-B♭"),
    key("hfs", 0, 6, "Hoch Fis", "High F♯"),
    key("fs", 2, 5, "Fis", "F♯"),
    key("eb", 2, 6, "Es", "E♭"),
    key("c", 2, 7, "C"),
];

const valves = (count: number) => Array.from({ length: count }, (_, i) => hole(String(i + 1), i, 0));

const woodwind = (
    id: string,
    keys: InstrumentKey[],
    fingerings: FingeringTable,
    extra: Partial<Instrument> = {},
): Instrument => ({
    id,
    group: "woodwind",
    kind: "keys",
    clef: "treble",
    keys,
    fingerings,
    specialTrills: [],
    noTrillKeys: ["R", "O", "O1", "O2", "w", "bis"],
    ...extra,
});

const brass = (
    id: string,
    clef: "treble" | "bass",
    keys: InstrumentKey[],
    fingerings: FingeringTable,
    kind: "valves" | "slide" = "valves",
): Instrument => ({ id, group: "brass", kind, clef, keys, fingerings, specialTrills: [], noTrillKeys: ["T"] });

// The piccolo has no foot joint: it starts at d¹ and lacks the foot keys.
const usesFoot = (fingering: string) => fingering.split(" ").some((id) => id === "c" || id === "cs");
const piccoloFingerings: FingeringTable = Object.fromEntries(
    Object.entries(FLUTE_FINGERINGS)
        .map(([note, all]) => [note, all.filter((f) => !usesFoot(f))] as const)
        .filter(([note, all]) => all.length > 0 && Number(note) <= 95),
);

// 7th harmonic (as¹) in raised third and second position, plus the F attachment.
const tromboneFingerings: FingeringTable = {
    ...brassTable(harmonics(46), SLIDE, 40, 70),
    47: ["p7", "V p2"],
    48: ["p6", "V p1"],
    66: ["p3", "p5"],
    67: ["p2", "p4"],
};

export const INSTRUMENTS: Instrument[] = [
    woodwind("flute", [...fluteKeys, key("cs", 2, 7, "Cis", "C♯"), key("c", 1, 7, "C")], FLUTE_FINGERINGS, {
        specialTrills: FLUTE_TRILLS,
    }),
    woodwind("piccolo", fluteKeys, piccoloFingerings, { specialTrills: FLUTE_TRILLS }),
    woodwind("oboe", oboeKeys, OBOE_FINGERINGS),
    woodwind("clarinet-german", germanClarinetKeys, GERMAN_CLARINET_FINGERINGS),
    woodwind("clarinet-boehm", boehmClarinetKeys, CLARINET_FINGERINGS, { specialTrills: BOEHM_CLARINET_TRILLS }),
    woodwind("saxophone", saxophoneKeys, SAXOPHONE_FINGERINGS, { specialTrills: SAXOPHONE_TRILLS }),
    woodwind("bassoon", bassoonKeys, BASSOON_FINGERINGS, { clef: "bass", specialTrills: BASSOON_TRILLS }),
    brass("trumpet", "treble", valves(3), brassTable(harmonics(60), THREE_VALVES, 54, 84)),
    brass("horn", "treble", [key("T", 0, 0, "D", "Th"), ...valves(3).map((k) => ({ ...k, col: k.col + 1 }))], doubleHornTable(42, 84)),
    brass("euphonium-treble", "treble", valves(4), brassTable(harmonics(60), FOUR_VALVES, 49, 84)),
    brass("euphonium-bass", "bass", valves(4), brassTable(harmonics(46), FOUR_VALVES, 35, 70)),
    brass(
        "trombone",
        "bass",
        [key("V", 0, 1, "QV", "F"), ...SLIDE.map((s, i) => hole(s.keys, i, 0, String(i + 1)))],
        tromboneFingerings,
        "slide",
    ),
    brass("tuba-bb", "bass", valves(4), brassTable(harmonics(34), FOUR_VALVES, 23, 58)),
    brass("tuba-eb", "bass", valves(4), brassTable(harmonics(39), FOUR_VALVES, 28, 63)),
    brass("tuba-f", "bass", valves(4), brassTable(harmonics(41), FOUR_VALVES, 30, 65)),
];

export const findInstrument = (id: string | undefined) => INSTRUMENTS.find((i) => i.id === id);
