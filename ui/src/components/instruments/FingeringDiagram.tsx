import { parseFingering } from "@/src/instruments/fingering";
import type { Fingering, Instrument } from "@/src/instruments/types";

type FingeringDiagramProps = {
    instrument: Instrument;
    fingering: Fingering;
    /** Keys that are trilled, drawn in the accent colour. */
    move?: string[];
    language: string;
    label: string;
    className?: string;
};

const COL = 34;
const ROW = 20;
const RADIUS = 8;

export const diagramGrid = (instrument: Instrument) => {
    const colWidth = instrument.kind === "keys" ? COL : 22;
    const cols = Math.max(...instrument.keys.map((k) => k.col)) + 1;
    const rows = Math.max(...instrument.keys.map((k) => k.row)) + 1;
    return { colWidth, cols, rows, width: cols * colWidth, height: rows * ROW };
};

export const FingeringDiagram = ({
    instrument,
    fingering,
    move = [],
    language,
    label,
    className = "max-w-full",
}: FingeringDiagramProps) => {
    const pressed = parseFingering(fingering);
    const { colWidth, width, height } = diagramGrid(instrument);

    return (
        <svg
            viewBox={`0 0 ${width} ${height}`}
            width={width * 1.15}
            height={height * 1.15}
            role="img"
            aria-label={label}
            className={className}
        >
            {instrument.keys.map((key) => {
                const amount = pressed.get(key.id) ?? 0;
                const trilled = move.includes(key.id);
                const x = key.col * colWidth + colWidth / 2;
                const y = key.row * ROW + ROW / 2;
                const fill = trilled ? "fill-orange-500" : amount === 1 ? "fill-foreground" : "fill-background";
                const text = trilled ? "fill-black" : amount === 1 ? "fill-background" : "fill-muted-foreground";
                const caption = language.startsWith("de") ? key.label.de : key.label.en;
                return (
                    <g key={key.id} data-key={key.id} data-state={trilled ? "trill" : amount > 0 ? "down" : "open"}>
                        {key.round ? (
                            <circle cx={x} cy={y} r={RADIUS} className={`${fill} stroke-foreground`} />
                        ) : (
                            <rect
                                x={x - colWidth / 2 + 1.5}
                                y={y - 7}
                                width={colWidth - 3}
                                height={14}
                                rx={4}
                                className={`${fill} ${amount || trilled ? "stroke-foreground" : "stroke-border"}`}
                            />
                        )}
                        {amount > 0 && amount < 1 && (
                            <path
                                d={`M ${x - RADIUS} ${y} A ${RADIUS} ${RADIUS} 0 0 0 ${x + RADIUS} ${y} Z`}
                                className="fill-foreground"
                            />
                        )}
                        <text
                            x={x}
                            y={y}
                            textAnchor="middle"
                            dominantBaseline="central"
                            fontSize={key.round ? 9 : caption.length > 5 ? 6.5 : 8}
                            className={amount > 0 && amount < 1 ? "fill-foreground" : text}
                        >
                            {amount > 0 && amount < 1 ? { 0.25: "¼", 0.5: "½", 0.75: "¾" }[amount] : caption}
                        </text>
                    </g>
                );
            })}
        </svg>
    );
};
