import type { SpecialTrill } from "./types";

// Trill fingerings that differ from the regular ones, i.e. a key stays down
// (or up) for the upper note. Cross-checked against the Woodwind Fingering
// Guide (wfg.woodwind.org). See docs/instrument-fingerings.md.

const trill = (from: number, interval: 1 | 2, hold: string, move: string): SpecialTrill => ({
    from,
    interval,
    hold,
    move: move.split(" "),
});

/** The same trills one register up, with the register key added. */
const andAbove = (trills: SpecialTrill[], shift: number, register: string): SpecialTrill[] => [
    ...trills,
    ...trills.map((t) => ({ ...t, from: t.from + shift, hold: `${register} ${t.hold}`.trim() })),
];

export const FLUTE_TRILLS: SpecialTrill[] = [
    ...andAbove(
        [
            trill(66, 1, "T 1 2 3 eb", "6"),
            trill(65, 1, "T 1 2 3 eb 6", "4"),
            trill(66, 2, "T 1 2 3 gs eb", "6"),
            trill(68, 1, "T 1 2 gs eb", "3"),
            trill(68, 2, "Tb 1 gs eb", "2 3"),
            trill(69, 1, "Tb 1 eb", "2"),
            trill(72, 2, "1 eb", "t1"),
            trill(73, 1, "eb", "t1"),
        ],
        12,
        "",
    ),
    trill(62, 2, "T 1 2 3 4 5", "6"),
    trill(74, 2, "T 2 3 4 5", "6"),
    trill(75, 1, "T 2 3 eb 4 5", "6"),
    trill(75, 2, "T 1 2 3 eb 4", "5 6"),
    trill(83, 2, "T 1 eb", "t1"),
];

export const BOEHM_CLARINET_TRILLS: SpecialTrill[] = [
    ...andAbove(
        [
            trill(52, 2, "T 1 2 3 el 4 5 6", "fs"),
            trill(54, 2, "T 1 2 3 fsl 4 5 6", "as"),
            trill(56, 1, "T 1 2 3 4 5 as", "6"),
            trill(56, 2, "T 1 2 3 4 as", "5 6"),
            trill(59, 2, "T 1 2 3 5", "cs"),
            trill(61, 1, "T 1 2 cs", "3"),
            trill(61, 2, "T 1 2 3 cs", "s4"),
            trill(63, 1, "T 1 s4", "2"),
            trill(63, 2, "T s4", "1 2"),
            trill(64, 2, "T 1", "s3 s4"),
        ],
        19,
        "R",
    ),
    trill(68, 1, "gs", "s2"),
    trill(68, 2, "gs", "s1"),
    trill(69, 1, "a", "s2"),
    trill(69, 2, "a", "s1"),
    trill(70, 1, "R a", "s2"),
    trill(70, 2, "R a", "s1 s2"),
];

export const SAXOPHONE_TRILLS: SpecialTrill[] = [
    trill(58, 2, "1 2 3 4 5 6 c", "bb"),
    trill(59, 1, "1 2 3 4 5 6 c", "h"),
    trill(60, 1, "1 2 3 4 5 6 c", "cs"),
    ...andAbove(
        [
            trill(63, 1, "1 2 3 4 5 eb", "6"),
            trill(63, 2, "1 2 3 4 eb", "5 6"),
            trill(66, 2, "1 2 3 gs", "5"),
            trill(68, 1, "1 2 gs", "3"),
            trill(68, 2, "1 bis gs", "2 3"),
            trill(70, 1, "1", "5"),
            trill(70, 2, "1 bis", "sc"),
        ],
        12,
        "O",
    ),
    trill(72, 2, "O 1 2 3 4 5 6", "c"),
    trill(73, 1, "", "pd"),
];

export const BASSOON_TRILLS: SpecialTrill[] = [trill(50, 1, "w 1 2", "tcs")];
