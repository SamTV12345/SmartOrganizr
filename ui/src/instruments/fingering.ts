import type { Fingering, Instrument } from "./types";

export type Trill = {
    from: number;
    to: number;
    /**
     * trill: keep `hold` down and move `move`.
     * lip: both notes share one fingering.
     * change: no dedicated trill fingering known, alternate the two regular fingerings.
     */
    kind: "trill" | "lip" | "change";
    hold: Fingering;
    move: string[];
    lower: Fingering;
    upper: Fingering;
};

export const parseFingering = (fingering: Fingering): Map<string, number> =>
    new Map(
        fingering
            .split(" ")
            .filter(Boolean)
            .map((token) => {
                const [id, amount] = token.split("@");
                return [id, amount ? Number(amount) : 1] as const;
            }),
    );

export const formatFingering = (keys: Map<string, number>): Fingering =>
    [...keys].map(([id, amount]) => (amount === 1 ? id : `${id}@${amount}`)).join(" ");

export const notesOf = (instrument: Instrument): number[] =>
    Object.keys(instrument.fingerings)
        .map(Number)
        .sort((a, b) => a - b);

const compare = (lower: Fingering, upper: Fingering) => {
    const a = parseFingering(lower);
    const b = parseFingering(upper);
    const hold = new Map([...a].filter(([id, amount]) => b.get(id) === amount));
    const move = [...new Set([...a.keys(), ...b.keys()])].filter((id) => !hold.has(id));
    // Only opening or only closing keys: the fingers move together as one trill.
    const oneWay = move.every((id) => !a.has(id)) || move.every((id) => !b.has(id));
    return { hold: formatFingering(hold), move, oneWay };
};

/**
 * Trill for `from` to `from + interval`, or undefined outside the range.
 * Uses the curated trill fingering when there is one, otherwise the pair of
 * fingerings that needs the fewest moving keys. An alternate fingering is only
 * worth it when it leaves a single moving key; brass sticks to the standard ones.
 */
export const trillFor = (instrument: Instrument, from: number, interval: 1 | 2): Trill | undefined => {
    const to = from + interval;
    const lowers = instrument.fingerings[from];
    const uppers = instrument.fingerings[to];
    if (!lowers || !uppers) return undefined;

    const regular = { from, to, lower: lowers[0], upper: uppers[0] };
    const special = instrument.specialTrills.find((s) => s.from === from && s.interval === interval);
    if (special) return { ...regular, kind: "trill", hold: special.hold, move: special.move };

    const options = instrument.group === "brass" ? 1 : undefined;
    const candidates = lowers.slice(0, options).flatMap((lower, i) =>
        uppers.slice(0, options).map((upper, j) => ({ ...compare(lower, upper), rank: i + j })),
    );
    const playable = candidates
        .filter(
            (c) =>
                c.oneWay &&
                (instrument.kind === "slide" ? c.move.length === 0 : c.move.length + c.rank <= 2) &&
                !c.move.some((id) => instrument.noTrillKeys.includes(id)),
        )
        .sort((a, b) => a.move.length - b.move.length || a.rank - b.rank)[0];

    if (!playable) return { ...regular, kind: "change", hold: "", move: [] };
    return {
        ...regular,
        kind: playable.move.length === 0 ? "lip" : "trill",
        hold: playable.hold,
        move: playable.move,
    };
};

export const trillsOf = (instrument: Instrument, interval: 1 | 2): Trill[] =>
    notesOf(instrument)
        .map((note) => trillFor(instrument, note, interval))
        .filter((trill): trill is Trill => trill !== undefined);
