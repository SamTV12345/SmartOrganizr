import { useTranslation } from "react-i18next";
import { parseFingering } from "@/src/instruments/fingering";
import type { Fingering, Instrument, InstrumentKey } from "@/src/instruments/types";

const ROUND_KEY = { keys: "finger", valves: "valve", slide: "position" } as const;

/** Spoken names for keys and fingerings, unambiguous without seeing the diagram. */
export const useKeyNames = (instrument: Instrument, language: string) => {
    const { t } = useTranslation();
    const labelOf = (key: InstrumentKey) => (language.startsWith("de") ? key.label.de : key.label.en);

    const keyName = (key: InstrumentKey): string => {
        const label = labelOf(key);
        if (key.round) return t(`fingeringQuiz.${ROUND_KEY[instrument.kind]}`, { key: label });
        // The bassoon has a B flat key for either thumb; the left hand is listed first.
        const same = instrument.keys.filter((other) => labelOf(other) === label);
        if (same.length < 2) return label;
        return t(`fingeringQuiz.hand.${same[0] === key ? "left" : "right"}`, { key: label });
    };

    const fingeringName = (fingering: Fingering): string => {
        const pressed = parseFingering(fingering);
        const names = instrument.keys
            .filter((key) => pressed.has(key.id))
            .map((key) =>
                pressed.get(key.id) === 1 ? keyName(key) : t("fingeringQuiz.half", { key: keyName(key) }),
            );
        return names.length > 0 ? names.join(", ") : t("help.open");
    };

    return { keyName, fingeringName };
};
