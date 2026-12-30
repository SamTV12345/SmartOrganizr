import { cn } from "@/src/lib/utils";
import { ReactNode, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { ArrowLeft } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { FingeringDiagram } from "@/src/components/instruments/FingeringDiagram";
import { StaffNote } from "@/src/components/instruments/StaffNote";
import { notesOf, parseFingering, trillsOf, type Trill } from "@/src/instruments/fingering";
import { findInstrument } from "@/src/instruments/instruments";
import { noteName } from "@/src/instruments/noteNames";
import type { Fingering, Instrument } from "@/src/instruments/types";

type Table = "fingerings" | "trills";
type Interval = 1 | 2;

export const HINTS = { keys: "help.fingerHint", valves: "help.valveHint", slide: "help.slideHint" } as const;

type ToggleProps<T> = { value: T; options: { value: T; label: string }[]; onChange: (value: T) => void };

export const Toggle = <T extends string | number>({ value, options, onChange }: ToggleProps<T>) => (
    <div className="flex gap-1" role="group">
        {options.map((option) => (
            <Button
                key={option.value}
                size="sm"
                variant={option.value === value ? "default" : "outline"}
                aria-pressed={option.value === value}
                onClick={() => onChange(option.value)}
            >
                {option.label}
            </Button>
        ))}
    </div>
);

export const Entry = ({ title, children }: { title: string; children: ReactNode }) => (
    <li className="flex flex-col items-center gap-2 rounded-md border p-3">
        <h2 className="text-center font-medium">{title}</h2>
        {children}
    </li>
);

export const InstrumentHelpView = () => {
    const { t, i18n } = useTranslation();
    const { instrumentId } = useParams();
    const [table, setTable] = useState<Table>("fingerings");
    const [interval, setInterval] = useState<Interval>(1);
    const instrument = findInstrument(instrumentId);
    const language = i18n.language;

    const backLink = (
        <Link to="/help" className="text-muted-foreground inline-flex items-center gap-1 text-sm hover:underline">
            <ArrowLeft className="size-4" /> {t("help.back")}
        </Link>
    );
    if (!instrument) {
        return (
            <div className="space-y-2 p-4 md:p-6">
                {backLink}
                <p>{t("help.notFound")}</p>
            </div>
        );
    }

    return (
        <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            {backLink}
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="text-3xl font-bold md:text-4xl">{t(`help.instrument.${instrument.id}.name`)}</h1>
                    <p className="text-muted-foreground text-sm">{t(`help.instrument.${instrument.id}.info`)}</p>
                </div>
                <Link to={`/help/instruments/${instrument.id}/quiz`} className={cn(buttonVariants({ variant: "outline" }))}>
                    {t("fingeringQuiz.title")}
                </Link>
            </div>
            <div className="flex flex-wrap gap-4">
                <Toggle<Table>
                    value={table}
                    onChange={setTable}
                    options={[
                        { value: "fingerings", label: t("help.fingerings") },
                        { value: "trills", label: t("help.trills") },
                    ]}
                />
                {table === "trills" && (
                    <Toggle<Interval>
                        value={interval}
                        onChange={setInterval}
                        options={[
                            { value: 1, label: t("help.semitone") },
                            { value: 2, label: t("help.wholeTone") },
                        ]}
                    />
                )}
            </div>
            <p className="text-muted-foreground text-sm">
                {t(HINTS[instrument.kind])}
                {table === "trills" && ` ${t("help.trillHint")}`}
            </p>
            <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,13rem),1fr))] gap-3">
                {table === "fingerings"
                    ? notesOf(instrument).map((note) => (
                          <NoteEntry key={note} instrument={instrument} note={note} language={language} />
                      ))
                    : trillsOf(instrument, interval).map((trill) => (
                          <TrillEntry
                              key={`${trill.from}-${trill.to}`}
                              instrument={instrument}
                              trill={trill}
                              language={language}
                          />
                      ))}
            </ul>
        </div>
    );
};

export const useFingeringText = (instrument: Instrument, language: string) => {
    const { t } = useTranslation();
    return (fingering: Fingering) => {
        const pressed = parseFingering(fingering);
        const labels = instrument.keys
            .filter((key) => pressed.has(key.id))
            .map((key) => (language.startsWith("de") ? key.label.de : key.label.en));
        return labels.length > 0 ? labels.join(", ") : t("help.open");
    };
};

const NoteEntry = ({ instrument, note, language }: { instrument: Instrument; note: number; language: string }) => {
    const { t } = useTranslation();
    const text = useFingeringText(instrument, language);
    const name = noteName(note, language);
    return (
        <Entry title={name}>
            <StaffNote notes={[note]} clef={instrument.clef} label={name} />
            {instrument.fingerings[note].map((fingering, index) => (
                <figure key={fingering} className="flex flex-col items-center gap-1">
                    {index > 0 && (
                        <figcaption className="text-muted-foreground text-xs">
                            {t("help.alternate", { number: index })}
                        </figcaption>
                    )}
                    <FingeringDiagram
                        instrument={instrument}
                        fingering={fingering}
                        language={language}
                        label={text(fingering)}
                    />
                </figure>
            ))}
        </Entry>
    );
};

const TrillEntry = ({ instrument, trill, language }: { instrument: Instrument; trill: Trill; language: string }) => {
    const { t } = useTranslation();
    const text = useFingeringText(instrument, language);
    const title = `${noteName(trill.from, language)} – ${noteName(trill.to, language)}`;
    const caption =
        trill.kind === "trill" ? t("help.trillWith", { keys: text(trill.move.join(" ")) }) : t(`help.${trill.kind}`);
    const diagrams = trill.kind === "change" ? [trill.lower, trill.upper] : [trill.hold];
    return (
        <Entry title={title}>
            <StaffNote notes={[trill.from, trill.to]} clef={instrument.clef} label={title} />
            <p className="text-muted-foreground text-center text-xs">{caption}</p>
            {diagrams.map((fingering, index) => (
                <FingeringDiagram
                    key={index}
                    instrument={instrument}
                    fingering={fingering}
                    move={trill.move}
                    language={language}
                    label={text(fingering)}
                />
            ))}
        </Entry>
    );
};
