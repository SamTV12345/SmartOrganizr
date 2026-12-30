import { useTranslation } from "react-i18next";
import { diagramGrid, FingeringDiagram } from "@/src/components/instruments/FingeringDiagram";
import { useKeyNames } from "@/src/components/instruments/useKeyNames";
import { parseFingering } from "@/src/instruments/fingering";
import { tapKey } from "@/src/instruments/quiz";
import type { Fingering, Instrument } from "@/src/instruments/types";

type FingeringInputProps = {
    instrument: Instrument;
    value: Fingering;
    onChange: (value: Fingering) => void;
    language: string;
};

// Makes every grid cell at least 46 x 42 px, big enough for a finger.
const SCALE = 2.1;

/** The fingering diagram with a transparent button on top of every key. */
export const FingeringInput = ({ instrument, value, onChange, language }: FingeringInputProps) => {
    const { t } = useTranslation();
    const { keyName } = useKeyNames(instrument, language);
    const pressed = parseFingering(value);
    const { cols, rows, width, height } = diagramGrid(instrument);

    return (
        <div
            role="group"
            aria-label={t("fingeringQuiz.input")}
            className="relative max-w-full"
            style={{ width: width * SCALE, aspectRatio: `${width} / ${height}` }}
        >
            <div aria-hidden="true">
                <FingeringDiagram
                    instrument={instrument}
                    fingering={value}
                    language={language}
                    label=""
                    className="h-auto w-full"
                />
            </div>
            {instrument.keys.map((key) => {
                const amount = pressed.get(key.id) ?? 0;
                return (
                    <button
                        key={key.id}
                        type="button"
                        aria-label={keyName(key)}
                        aria-pressed={amount === 0 ? false : amount === 1 ? true : "mixed"}
                        onClick={() => onChange(tapKey(instrument, value, key))}
                        className="focus-visible:ring-ring absolute cursor-pointer touch-manipulation rounded-md outline-none focus-visible:ring-[3px]"
                        style={{
                            left: `${(key.col / cols) * 100}%`,
                            top: `${(key.row / rows) * 100}%`,
                            width: `${100 / cols}%`,
                            height: `${100 / rows}%`,
                        }}
                    />
                );
            })}
        </div>
    );
};
