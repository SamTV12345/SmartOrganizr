import { useState } from "react";
import { useTranslation } from "react-i18next";
import { $api } from "@/src/api/client";
import { Button } from "@/components/ui/button";
import { FormInput } from "./form/FormInput";

export type PickedNote = { id: string; name: string; composer?: string };

type NotePickerProps = {
    label: string;
    existingIds?: string[];
    onPick: (note: PickedNote) => void;
};

/** Finds a piece by title in the whole library, however large it is. */
export const NotePicker = ({ label, existingIds = [], onPick }: NotePickerProps) => {
    const { t } = useTranslation();
    const [term, setTerm] = useState("");
    const query = term.trim();
    const { data, isFetching } = $api.useQuery(
        "get",
        "/v1/elements/notes",
        { params: { query: { page: 0, noteName: query } } },
        { enabled: query.length >= 2 },
    );
    const results = (data?._embedded?.noteRepresentationModelList ?? []).filter((note) => !existingIds.includes(note.id));

    return (
        <div data-testid="note-picker">
            <FormInput id="noteSearch" label={label} value={term} onChange={setTerm} />
            {query.length >= 2 && (
                <ul className="mt-2 space-y-1.5">
                    {results.slice(0, 10).map((note) => (
                        <li key={note.id}>
                            <Button
                                type="button"
                                variant="outline"
                                className="h-auto w-full justify-start py-2 text-left whitespace-normal"
                                onClick={() => {
                                    onPick({ id: note.id, name: note.name, composer: note.author?.name });
                                    setTerm("");
                                }}
                            >
                                <span>
                                    <span className="block">{note.name}</span>
                                    {note.author?.name && (
                                        <span className="text-muted-foreground block text-sm font-normal">{note.author.name}</span>
                                    )}
                                </span>
                            </Button>
                        </li>
                    ))}
                    {!isFetching && results.length === 0 && (
                        <li className="text-muted-foreground text-sm">{t("noNotesFound")}</li>
                    )}
                </ul>
            )}
        </div>
    );
};
