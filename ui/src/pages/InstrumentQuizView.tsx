import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { ArrowLeft, Check, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { FingeringDiagram } from "@/src/components/instruments/FingeringDiagram";
import { FingeringInput } from "@/src/components/instruments/FingeringInput";
import { StaffNote } from "@/src/components/instruments/StaffNote";
import { useKeyNames } from "@/src/components/instruments/useKeyNames";
import { notesOf } from "@/src/instruments/fingering";
import { findInstrument } from "@/src/instruments/instruments";
import { noteName } from "@/src/instruments/noteNames";
import {
    defaultSettings,
    drawRound,
    emptyAnswer,
    halfKeysOf,
    isCorrect,
    quizNotes,
    ROUND_LENGTH,
    withFrom,
    withTo,
    type QuizSettings,
} from "@/src/instruments/quiz";
import type { Fingering, Instrument } from "@/src/instruments/types";

export const InstrumentQuizView = () => {
    const { t } = useTranslation();
    const { instrumentId } = useParams();
    const instrument = findInstrument(instrumentId);

    return (
        <div className="mx-auto w-full max-w-xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <Link
                to={instrument ? `/help/instruments/${instrument.id}` : "/help"}
                className="text-muted-foreground inline-flex items-center gap-1 text-sm hover:underline"
            >
                <ArrowLeft className="size-4" /> {t(instrument ? "fingeringQuiz.back" : "help.back")}
            </Link>
            {instrument ? <Quiz key={instrument.id} instrument={instrument} /> : <p>{t("help.notFound")}</p>}
        </div>
    );
};

const Quiz = ({ instrument }: { instrument: Instrument }) => {
    const { t, i18n } = useTranslation();
    const language = i18n.language;
    const [settings, setSettings] = useState(() => defaultSettings(instrument));
    const [showName, setShowName] = useState(true);
    /** Notes of the running round, null while the settings are shown. */
    const [round, setRound] = useState<number[] | null>(null);
    const [index, setIndex] = useState(0);
    const [wrong, setWrong] = useState<number[]>([]);

    const start = (notes: number[]) => {
        setRound(notes);
        setIndex(0);
        setWrong([]);
    };
    const startNew = () => start(drawRound(quizNotes(instrument, settings), ROUND_LENGTH));
    const missed = [...new Set(wrong)];

    return (
        <>
            <div>
                <h1 className="text-3xl font-bold md:text-4xl">{t("fingeringQuiz.title")}</h1>
                <p className="text-muted-foreground text-sm">{t(`help.instrument.${instrument.id}.name`)}</p>
            </div>
            {!round ? (
                <Settings
                    instrument={instrument}
                    language={language}
                    settings={settings}
                    onChange={setSettings}
                    onStart={startNew}
                />
            ) : index < round.length ? (
                <Question
                    key={index}
                    instrument={instrument}
                    language={language}
                    note={round[index]}
                    number={index + 1}
                    total={round.length}
                    showName={showName}
                    onShowName={setShowName}
                    onWrong={() => setWrong([...wrong, round[index]])}
                    onNext={() => setIndex(index + 1)}
                />
            ) : (
                <section className="space-y-4">
                    <div role="status">
                        <h2 className="text-lg font-medium">{t("fingeringQuiz.result")}</h2>
                        <p className="text-3xl font-bold md:text-4xl">
                            {t("fingeringQuiz.score", { correct: round.length - wrong.length, total: round.length })}
                        </p>
                    </div>
                    {missed.length > 0 && (
                        <div>
                            <p className="text-muted-foreground text-sm">{t("fingeringQuiz.wrongNotes")}</p>
                            <ul className="mt-2 flex flex-wrap gap-2">
                                {missed.map((note) => (
                                    <li key={note} className="rounded-md border px-3 py-1">
                                        {noteName(note, language)}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                    <div className="flex flex-wrap gap-2">
                        {missed.length > 0 && (
                            <Button size="lg" onClick={() => start(drawRound(missed, missed.length))}>
                                {t("fingeringQuiz.retry")}
                            </Button>
                        )}
                        <Button size="lg" variant={missed.length > 0 ? "outline" : "default"} onClick={startNew}>
                            {t("fingeringQuiz.newRound")}
                        </Button>
                        <Button size="lg" variant="outline" onClick={() => setRound(null)}>
                            {t("fingeringQuiz.settings")}
                        </Button>
                    </div>
                </section>
            )}
        </>
    );
};

type SettingsProps = {
    instrument: Instrument;
    language: string;
    settings: QuizSettings;
    onChange: (settings: QuizSettings) => void;
    onStart: () => void;
};

const Settings = ({ instrument, language, settings, onChange, onStart }: SettingsProps) => {
    const { t } = useTranslation();
    const options = notesOf(instrument).map((note) => ({ value: note, label: noteName(note, language) }));
    const enough = quizNotes(instrument, settings).length > 1;
    const ends = [
        { id: "quiz-from", label: t("fingeringQuiz.from"), value: settings.from, change: withFrom },
        { id: "quiz-to", label: t("fingeringQuiz.to"), value: settings.to, change: withTo },
    ];

    return (
        <section className="space-y-4">
            <p>{t("fingeringQuiz.intro")}</p>
            <div className="flex flex-wrap gap-4">
                {ends.map((end) => (
                    <div key={end.id} className="space-y-2">
                        <Label htmlFor={end.id}>{end.label}</Label>
                        <Select
                            items={options}
                            value={end.value}
                            onValueChange={(note) => note !== null && onChange(end.change(settings, note))}
                        >
                            <SelectTrigger id={end.id} className="w-36">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {options.map((option) => (
                                    <SelectItem key={option.value} value={option.value}>
                                        {option.label}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                ))}
            </div>
            <Label className="min-h-10">
                <Checkbox
                    checked={settings.accidentals}
                    onCheckedChange={(checked) => onChange({ ...settings, accidentals: checked === true })}
                />
                {t("fingeringQuiz.accidentals")}
            </Label>
            {!enough && (
                <p role="alert" className="text-destructive text-sm">
                    {t("fingeringQuiz.tooFewNotes")}
                </p>
            )}
            <Button size="lg" disabled={!enough} onClick={onStart}>
                {t("fingeringQuiz.start")}
            </Button>
        </section>
    );
};

type QuestionProps = {
    instrument: Instrument;
    language: string;
    note: number;
    number: number;
    total: number;
    showName: boolean;
    onShowName: (show: boolean) => void;
    onWrong: () => void;
    onNext: () => void;
};

const Question = (props: QuestionProps) => {
    const { instrument, language, note, number, total, showName, onShowName, onWrong, onNext } = props;
    const { t } = useTranslation();
    const { fingeringName } = useKeyNames(instrument, language);
    const [answer, setAnswer] = useState<Fingering>(() => emptyAnswer(instrument));
    const [checked, setChecked] = useState(false);
    const correct = isCorrect(instrument, note, answer);
    const name = noteName(note, language);
    const nameVisible = showName || checked;

    const check = () => {
        setChecked(true);
        if (!correct) onWrong();
    };

    const diagram = (fingering: Fingering) => (
        <FingeringDiagram
            instrument={instrument}
            fingering={fingering}
            language={language}
            label={fingeringName(fingering)}
        />
    );

    return (
        <section className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-x-4">
                <h2 className="text-muted-foreground text-sm">{t("fingeringQuiz.progress", { number, total })}</h2>
                <Label className="min-h-10">
                    <Checkbox checked={showName} onCheckedChange={(value) => onShowName(value === true)} />
                    {t("fingeringQuiz.showName")}
                </Label>
            </div>
            <div className="flex flex-col items-center gap-1">
                <StaffNote
                    notes={[note]}
                    clef={instrument.clef}
                    label={nameVisible ? name : t("fingeringQuiz.hiddenNote")}
                />
                <p className="min-h-7 text-lg font-medium" data-testid="quiz-note-name">
                    {nameVisible && name}
                </p>
            </div>
            <div role="status">
                {checked && (
                    <p className="flex items-center justify-center gap-2 font-medium">
                        {correct ? <Check className="size-5 text-ok" /> : <X className="text-destructive size-5" />}
                        {t(correct ? "fingeringQuiz.correct" : "fingeringQuiz.wrong")}
                    </p>
                )}
            </div>
            {!checked ? (
                <div className="flex flex-col items-center gap-3">
                    <p className="text-muted-foreground text-center text-sm">
                        {t(instrument.kind === "slide" ? "fingeringQuiz.slideHint" : "fingeringQuiz.tapHint")}
                        {halfKeysOf(instrument).size > 0 && ` ${t("fingeringQuiz.halfHint")}`}
                    </p>
                    <FingeringInput instrument={instrument} value={answer} onChange={setAnswer} language={language} />
                </div>
            ) : (
                <div className="flex flex-wrap justify-center gap-4">
                    <figure className="flex flex-col items-center gap-2">
                        <figcaption className="text-sm">{t("fingeringQuiz.yourAnswer")}</figcaption>
                        {diagram(answer)}
                    </figure>
                    {!correct && (
                        <figure className="flex flex-col items-center gap-2">
                            <figcaption className="text-sm">{t("fingeringQuiz.rightAnswer")}</figcaption>
                            {diagram(instrument.fingerings[note][0])}
                        </figure>
                    )}
                </div>
            )}
            <Button size="lg" className="w-full" onClick={checked ? onNext : check}>
                {t(!checked ? "fingeringQuiz.check" : number < total ? "fingeringQuiz.next" : "fingeringQuiz.finish")}
            </Button>
        </section>
    );
};
