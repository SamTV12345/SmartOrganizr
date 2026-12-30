import { GLYPHS } from "@/src/instruments/glyphs";
import { isSharp, staffStep } from "@/src/instruments/noteNames";

type StaffNoteProps = { notes: number[]; clef: "treble" | "bass"; label: string };

// Staff space = 10 units, the bottom line sits at y = 0.
const BOTTOM_LINE = { treble: 4 * 7 + 2, bass: 2 * 7 + 4 }; // e¹ / G
const LINES = [0, -10, -20, -30, -40];
const FIRST_NOTE_X = 58;
const NOTE_GAP = 46;

export const StaffNote = ({ notes, clef, label }: StaffNoteProps) => {
    const placed = notes.map((note, index) => ({
        note,
        x: FIRST_NOTE_X + index * NOTE_GAP,
        y: -(staffStep(note) - BOTTOM_LINE[clef]) * 5,
    }));
    const width = FIRST_NOTE_X + (notes.length - 1) * NOTE_GAP + 28;
    const top = Math.min(-58, ...placed.map((n) => n.y - 10));
    const bottom = Math.max(20, ...placed.map((n) => n.y + 10));

    return (
        <svg
            viewBox={`0 ${top} ${width} ${bottom - top}`}
            width={width}
            height={bottom - top}
            role="img"
            aria-label={label}
            className="max-w-full"
        >
            <g stroke="currentColor" strokeWidth={1.2}>
                {LINES.map((y) => (
                    <line key={y} x1={0} x2={width} y1={y} y2={y} />
                ))}
                {placed.flatMap(({ x, y }) => {
                    const ledgers: number[] = [];
                    for (let line = 10; line <= y; line += 10) ledgers.push(line);
                    for (let line = -50; line >= y; line -= 10) ledgers.push(line);
                    return ledgers.map((line) => (
                        <line key={`${x}-${line}`} x1={x - 5} x2={x + 22} y1={line} y2={line} />
                    ));
                })}
            </g>
            <g fill="currentColor">
                <path
                    d={clef === "treble" ? GLYPHS.gClef : GLYPHS.fClef}
                    transform={`translate(4 ${clef === "treble" ? -10 : -30})`}
                />
                {placed.map(({ note, x, y }) => (
                    <g key={note} transform={`translate(${x} ${y})`}>
                        <path d={GLYPHS.note} />
                        {isSharp(note) && <path d={GLYPHS.sharp} transform="translate(-14 0)" />}
                    </g>
                ))}
            </g>
        </svg>
    );
};
