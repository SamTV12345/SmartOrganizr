import { ReactNode, useState } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { ArrowLeft } from "lucide-react";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { FingeringDiagram } from "@/src/components/instruments/FingeringDiagram";
import { StaffNote } from "@/src/components/instruments/StaffNote";
import { midiOf, noteName, type Pitch } from "@/src/instruments/noteNames";
import {
    between,
    isMinor,
    keyOf,
    keysOf,
    SCALE_TYPES,
    scaleFor,
    signatureNotes,
    soundingKey,
    spelledNotesOf,
    tonicName,
    tonicOf,
    transpose,
    writtenKey,
    type Direction,
    type Key,
    type ScaleType,
} from "@/src/instruments/scales";
import { findTuning, TUNINGS, type Tuning } from "@/src/instruments/tunings";
import { Entry, HINTS, Toggle, useFingeringText } from "@/src/pages/InstrumentHelpView";

type View = "scales" | "transpose";
type Pitched = "sounding" | "written";

const Field = ({ label, children }: { label: string; children: ReactNode }) => (
    <div className="min-w-0 space-y-1">
        <p className="text-sm font-medium">{label}</p>
        {children}
    </div>
);

type PickerProps = {
    label: string;
    value: string;
    options: { value: string; label: string }[];
    onChange: (value: string) => void;
};

const Picker = ({ label, value, options, onChange }: PickerProps) => (
    <Field label={label}>
        <Select items={options} value={value} onValueChange={(next) => next !== null && onChange(next)}>
            <SelectTrigger className="w-full" aria-label={label}>
                <SelectValue />
            </SelectTrigger>
            <SelectContent alignItemWithTrigger={false}>
                {options.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                        {option.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    </Field>
);

const useLabels = () => {
    const { t, i18n } = useTranslation();
    const language = i18n.language;
    const tuningName = ({ id, instrument }: Tuning) =>
        t([`scales.tuning.${id}`, `help.instrument.${instrument.id}.name`]);
    const keyName = (key: Key) => {
        const tonic = tonicName(key, language);
        if (key.minor) return t("scales.minorKey", { tonic });
        return t("scales.majorKey", { tonic: tonic.charAt(0).toUpperCase() + tonic.slice(1) });
    };
    const signature = (key: Key) => {
        if (key.signature === 0) return t("scales.noAccidentals");
        return t(key.signature > 0 ? "scales.sharps" : "scales.flats", {
            number: Math.abs(key.signature),
            notes: signatureNotes(key, language).join(", "),
        });
    };
    return { t, language, tuningName, keyName, signature };
};

const PlayedNote = ({ tuning, pitch }: { tuning: Tuning; pitch: Pitch }) => {
    const { t, language } = useLabels();
    const { instrument } = tuning;
    const text = useFingeringText(instrument, language);
    const fingering = instrument.fingerings[midiOf(pitch)]?.[0];
    if (fingering === undefined) {
        return <p className="text-muted-foreground text-center text-sm">{t("scales.outOfRange")}</p>;
    }
    return (
        <>
            <StaffNote notes={[pitch]} clef={instrument.clef} label={noteName(pitch, language)} />
            <FingeringDiagram
                instrument={instrument}
                fingering={fingering}
                language={language}
                label={text(fingering)}
            />
        </>
    );
};

export const ScalesHelpView = () => {
    const { t, tuningName } = useLabels();
    const [view, setView] = useState<View>("scales");
    const tuningOptions = TUNINGS.map((tuning) => ({ value: tuning.id, label: tuningName(tuning) }));
    return (
        <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <Link to="/help" className="text-muted-foreground inline-flex items-center gap-1 text-sm hover:underline">
                <ArrowLeft className="size-4" /> {t("help.back")}
            </Link>
            <div>
                <h1 className="text-3xl font-bold md:text-4xl">{t("scales.title")}</h1>
                <p className="text-muted-foreground text-sm">{t("scales.hint")}</p>
            </div>
            <Toggle<View>
                value={view}
                onChange={setView}
                options={[
                    { value: "scales", label: t("scales.scales") },
                    { value: "transpose", label: t("scales.transpose") },
                ]}
            />
            {view === "scales" ? <Scales tuningOptions={tuningOptions} /> : <Transposer tuningOptions={tuningOptions} />}
        </div>
    );
};

const Scales = ({ tuningOptions }: { tuningOptions: PickerProps["options"] }) => {
    const { t, language, keyName, signature } = useLabels();
    const [tuningId, setTuningId] = useState("clarinet-german-bb");
    const [pitched, setPitched] = useState<Pitched>("sounding");
    const [tonic, setTonic] = useState(-2);
    const [type, setType] = useState<ScaleType>("major");
    const [direction, setDirection] = useState<Direction>("up");

    const tuning = findTuning(tuningId);
    const chromatic = type === "chromatic";
    const key = keyOf(tonic, isMinor(type));
    const written = pitched === "written" ? key : writtenKey(key, tuning.transposition);
    const sounding = pitched === "sounding" ? key : soundingKey(key, tuning.transposition);
    const name = (k: Key) => (chromatic ? tonicName(k, language) : keyName(k));
    const notes = scaleFor(tuning.instrument, tuning.transposition, written, sounding, type, direction);

    return (
        <>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Picker
                    label={t("scales.instrumentLabel")}
                    value={tuningId}
                    options={tuningOptions}
                    onChange={setTuningId}
                />
                <Picker
                    label={t("scales.scale")}
                    value={type}
                    options={SCALE_TYPES.map((value) => ({ value, label: t(`scales.type.${value}`) }))}
                    onChange={(value) => setType(value as ScaleType)}
                />
                <Picker
                    label={t(chromatic ? "scales.startNote" : "scales.key")}
                    value={String(tonicOf(key))}
                    options={keysOf(key.minor).map((k) => ({ value: String(tonicOf(k)), label: name(k) }))}
                    onChange={(value) => setTonic(Number(value))}
                />
                <Field label={t(chromatic ? "scales.startNoteIs" : "scales.keyIs")}>
                    <Toggle<Pitched>
                        value={pitched}
                        onChange={setPitched}
                        options={[
                            { value: "sounding", label: t("scales.sounding") },
                            { value: "written", label: t("scales.written") },
                        ]}
                    />
                </Field>
                <Field label={t("scales.direction")}>
                    <Toggle<Direction>
                        value={direction}
                        onChange={setDirection}
                        options={[
                            { value: "up", label: t("scales.up") },
                            { value: "down", label: t("scales.down") },
                        ]}
                    />
                </Field>
            </div>
            <div className="rounded-md border p-3" data-testid="scale-keys">
                <p className="font-medium">
                    {t("scales.soundingName", { name: name(sounding) })} ={" "}
                    {t("scales.writtenName", { name: name(written) })}
                </p>
                {!chromatic && (
                    <p className="text-muted-foreground text-sm">
                        {t("scales.sounding")}: {signature(sounding)} · {t("scales.written")}: {signature(written)}
                    </p>
                )}
            </div>
            <p className="text-muted-foreground text-sm">
                {t("scales.range")} {t(HINTS[tuning.instrument.kind])}
            </p>
            <ol className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,13rem),1fr))] gap-3">
                {notes.map((note) => (
                    <Entry key={note.written.step * 10 + note.written.alter} title={noteName(note.written, language)}>
                        {tuning.transposition.semitones !== 0 && (
                            <p className="text-muted-foreground text-xs">
                                {t("scales.sounds", { note: noteName(note.sounding, language) })}
                            </p>
                        )}
                        <PlayedNote tuning={tuning} pitch={note.written} />
                    </Entry>
                ))}
            </ol>
        </>
    );
};

const Transposer = ({ tuningOptions }: { tuningOptions: PickerProps["options"] }) => {
    const { t, language, tuningName, keyName, signature } = useLabels();
    const [what, setWhat] = useState<"note" | "key">("note");
    const [fromId, setFromId] = useState("trumpet");
    const [toId, setToId] = useState("saxophone-alto");
    const [noteId, setNoteId] = useState("29:0"); // d¹
    const [keyId, setKeyId] = useState("0:major");

    const from = findTuning(fromId);
    const to = findTuning(toId);
    const interval = between(from.transposition, to.transposition);

    const idOf = ({ step, alter }: Pitch) => `${step}:${alter}`;
    const available = spelledNotesOf(from.instrument);
    // A note outside the new instrument's range falls back to the middle of it.
    const note = available.find((p) => idOf(p) === noteId) ?? available[Math.floor(available.length / 2)];
    const target = transpose(note, interval);

    const keyIdOf = (k: Key) => `${k.signature}:${k.minor ? "minor" : "major"}`;
    const keys = [...keysOf(false), ...keysOf(true)];
    const key = keys.find((k) => keyIdOf(k) === keyId)!;
    const targetKey = soundingKey(key, interval);

    const distance = Math.abs(interval.semitones);
    const parts = [
        distance >= 12 && t(`scales.octave.${Math.floor(distance / 12)}`),
        distance % 12 > 0 && t(`scales.interval.${distance % 12}`),
    ].filter(Boolean);
    const relation =
        distance === 0
            ? t("scales.sameNotation")
            : t(interval.semitones > 0 ? "scales.higher" : "scales.lower", {
                  from: tuningName(from),
                  to: tuningName(to),
                  interval: parts.join(` ${t("scales.and")} `),
              });

    return (
        <>
            <Field label={t("scales.what")}>
                <Toggle<"note" | "key">
                    value={what}
                    onChange={setWhat}
                    options={[
                        { value: "note", label: t("scales.note") },
                        { value: "key", label: t("scales.key") },
                    ]}
                />
            </Field>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Picker label={t("scales.from")} value={fromId} options={tuningOptions} onChange={setFromId} />
                {what === "note" ? (
                    <Picker
                        label={t("scales.writtenNote")}
                        value={idOf(note)}
                        options={available.map((p) => ({ value: idOf(p), label: noteName(p, language) }))}
                        onChange={setNoteId}
                    />
                ) : (
                    <Picker
                        label={t("scales.writtenKey")}
                        value={keyId}
                        options={keys.map((k) => ({ value: keyIdOf(k), label: keyName(k) }))}
                        onChange={setKeyId}
                    />
                )}
                <Picker label={t("scales.to")} value={toId} options={tuningOptions} onChange={setToId} />
            </div>
            <ul className="grid gap-3 sm:grid-cols-2">
                {[
                    { label: t("scales.reads", { instrument: tuningName(from) }), tuning: from, pitch: note, key },
                    {
                        label: t("scales.plays", { instrument: tuningName(to) }),
                        tuning: to,
                        pitch: target,
                        key: targetKey,
                    },
                ].map((side, index) => (
                    <Entry key={index} title={what === "note" ? noteName(side.pitch, language) : keyName(side.key)}>
                        <p className="text-muted-foreground text-center text-sm">{side.label}</p>
                        {what === "note" ? (
                            <PlayedNote tuning={side.tuning} pitch={side.pitch} />
                        ) : (
                            <p className="text-sm">{signature(side.key)}</p>
                        )}
                    </Entry>
                ))}
            </ul>
            <div className="text-sm">
                <p>
                    {what === "note"
                        ? t("scales.soundsBoth", { note: noteName(transpose(note, from.transposition), language) })
                        : t("scales.keySoundsBoth", { key: keyName(soundingKey(key, from.transposition)) })}
                </p>
                <p className="text-muted-foreground">{relation}</p>
            </div>
        </>
    );
};
