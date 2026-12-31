import { Button } from "@/components/ui/button";
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogFooter,
    DialogTitle,
    DialogTrigger,
} from "@/components/ui/dialog";
import { Loader, PlusIcon } from "lucide-react";
import { useTranslation } from "react-i18next";
import i18n from "@/src/language/i18n";
import { z } from "zod";
import { useEffect, useRef, useState, type ChangeEvent } from "react";
import { useForm, useWatch } from "react-hook-form";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import { apiURL } from "@/src/Keycloak";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Checkbox } from "@/components/ui/checkbox";
import {
    Form,
    FormControl,
    FormField,
    FormItem,
    FormLabel,
    FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { FolderItem, FolderPostDto } from "@/src/models/Folder";
import { addAsParent, addChild } from "@/src/utils/ElementUtils";
import { NoteItem, NotePostDto } from "@/src/models/NoteItem";
import { ElementItem } from "@/src/models/ElementItem";
import { standardSchemaResolver } from "@hookform/resolvers/standard-schema";
import { Label } from "@/components/ui/label";
import { ParentFolderSearchBar } from "@/src/components/searchBars/ParentFolderSearchBar";
import { NoteAuthorCreateSearchBar } from "@/src/components/searchBars/NoteAuthorCreateSearchBar";
import {
    setElementParentName,
    setElementSelectedAuthorName,
} from "@/src/ElementCreateSlice";
import { useAppDispatch } from "@/src/store/hooks";
import { pagesProblem, uploadPages } from "@/src/api/notePages";
import { SheetFilesPicker } from "@/src/components/notes/SheetFilesPicker";
import { useFirstPage } from "@/src/components/notes/useFirstPage";
import { firstPageOf } from "@/src/utils/sheetPages";
import { Author } from "@/src/models/Author";
import { Page } from "@/src/models/Page";
import { AuthorEmbeddedContainer } from "@/src/models/AuthorEmbeddedContainer";
import { WorkAutocompleteInput } from "@/src/components/searchBars/WorkAutocompleteInput";
import { AuthorConflictDialog } from "@/src/components/AuthorConflictDialog";
import { AuthorDisambiguationDialog } from "@/src/components/AuthorDisambiguationDialog";
import { InlineAuthorCreateDialog } from "@/src/components/InlineAuthorCreateDialog";
import { createWorkFromWikidata } from "@/src/api/autocomplete";
import { identifyMusicFromImage } from "@/src/api/identifyMusic";
import { compressImageForAI } from "@/src/utils/ImageUtils";
import { Sparkles } from "lucide-react";
import type {
    AutocompleteAuthor,
    AutocompleteWork,
    WorkFromWikidataConflict,
} from "@/src/api/types";

/* ------------------------------------------------------------------ */
/* Zod schemas (module-level, never recreated)                         */
/* ------------------------------------------------------------------ */

// A function, so that the message follows the current language.
const required = { error: () => i18n.t("fieldRequired") };

const folderSchema = z.object({
    type: z.literal("folder"),
    name: z.string().min(1, required),
    description: z.string(),
    parentId: z.string(),
});

const noteSchema = z.object({
    type: z.literal("note"),
    name: z.string().min(1, required),
    description: z.string().optional(),
    numberOfPages: z.number().min(1, required),
    authorId: z.string(),
    authorName: z.string().min(1, required),
    arrangerId: z.string().optional(),
    arrangerName: z.string().optional(),
    parentId: z.string().min(1, required),
    extraInformation: z.string().optional(),
});

const schema = z.discriminatedUnion("type", [folderSchema, noteSchema]);

export type FormValues = z.infer<typeof schema>;

/* ------------------------------------------------------------------ */
/* Default values                                                      */
/* ------------------------------------------------------------------ */

const FOLDER_DEFAULTS: Extract<FormValues, { type: "folder" }> = {
    type: "folder",
    name: "",
    description: "",
    parentId: "",
};

const NOTE_DEFAULTS: Extract<FormValues, { type: "note" }> = {
    type: "note",
    name: "",
    description: "",
    parentId: "",
    authorId: "",
    authorName: "",
    arrangerId: "",
    arrangerName: "",
    numberOfPages: 1,
    extraInformation: "",
};

const CREATE_ANOTHER_STORAGE_KEY = "createAnother:elements";

const readCreateAnother = (): boolean => {
    try {
        return localStorage.getItem(CREATE_ANOTHER_STORAGE_KEY) === "true";
    } catch {
        return false;
    }
};

const writeCreateAnother = (value: boolean): void => {
    try {
        localStorage.setItem(CREATE_ANOTHER_STORAGE_KEY, String(value));
    } catch {
        // localStorage unavailable (privacy mode, SSR) — silently ignore
    }
};

/* ------------------------------------------------------------------ */
/* API helpers (module-level)                                          */
/* ------------------------------------------------------------------ */

const createFolder = async (folder: FolderPostDto): Promise<FolderItem> => {
    const response = await axios.post(
        `${apiURL}/v1/elements/folders`,
        folder
    );
    return response.data;
};

const updateNote = async (id: string, note: NotePostDto): Promise<NoteItem> =>
    (await axios.patch<NoteItem>(`${apiURL}/v1/elements/notes/${id}`, note)).data;

const createNote = async (note: NotePostDto): Promise<NoteItem> => {
    const response = await axios.post(`${apiURL}/v1/elements/notes`, note);
    return response.data;
};

export const normalizeAuthorName = (authorName: string): string =>
    authorName.replace(/\s+/g, " ").trim();

const findAuthorByName = async (authorName: string): Promise<Author | null> => {
    const matches = await findAllAuthorsByExactName(authorName);
    return matches[0] ?? null;
};

// findAllAuthorsByExactName returns every local author whose normalized name
// matches the needle. Used by the disambiguation flow: 0 -> create new,
// 1 -> reuse silently, 2+ -> ask the user which one is meant.
const findAllAuthorsByExactName = async (authorName: string): Promise<Author[]> => {
    const response = await axios.get<Page<AuthorEmbeddedContainer<Author>>>(
        `${apiURL}/v1/authors?page=0&name=${encodeURIComponent(authorName)}`
    );
    const authors = response.data._embedded?.authorRepresentationModelList ?? [];
    const needle = normalizeAuthorName(authorName).toLocaleLowerCase();
    return authors.filter(
        (a) => normalizeAuthorName(a.name).toLocaleLowerCase() === needle
    );
};

export const findOrCreateAuthorId = async (authorName: string): Promise<string> => {
    const normalizedName = normalizeAuthorName(authorName);
    const existingAuthor = await findAuthorByName(normalizedName);
    if (existingAuthor?.id) return existingAuthor.id;

    const response = await axios.post<Author>(`${apiURL}/v1/authors`, {
        name: normalizedName,
        extraInformation: "",
    });
    return response.data.id;
};

/* ------------------------------------------------------------------ */
/* Component                                                           */
/* ------------------------------------------------------------------ */

export function CreateFolderOrNote() {
    const { t } = useTranslation();
    const queryClient = useQueryClient();
    const dispatch = useAppDispatch();
    const [open, setOpen] = useState(false);
    /** Photos and PDFs that become the pages of the piece. */
    const [files, setFiles] = useState<File[]>([]);
    const [pagesError, setPagesError] = useState<string | null>(null);
    const [isSaving, setIsSaving] = useState(false);
    /** Saved already, but something after that failed: saving again must not create a second one. */
    const created = useRef<NoteItem | null>(null);
    const [createAnother, setCreateAnotherState] = useState<boolean>(readCreateAnother);
    const [justSaved, setJustSaved] = useState(false);
    const justSavedTimerRef = useRef<number | null>(null);
    const nameInputRef = useRef<HTMLInputElement | null>(null);

    // Wikidata flow state. pendingWikidata holds the original external pick so
    // the conflict-resolution buttons can retry the same work.
    const [conflict, setConflict] = useState<WorkFromWikidataConflict | null>(null);
    const [pendingWikidata, setPendingWikidata] = useState<AutocompleteWork | null>(null);
    const [wikidataError, setWikidataError] = useState<string | null>(null);
    const [authorCreateOpen, setAuthorCreateOpen] = useState(false);
    const [authorDisambig, setAuthorDisambig] = useState<{
        name: string;
        candidates: Author[];
        pendingValues: Extract<FormValues, { type: "note" }>;
    } | null>(null);
    const [isAIScanning, setIsAIScanning] = useState(false);
    const [aiScanError, setAiScanError] = useState<string | null>(null);
    const [aiSuggestion, setAiSuggestion] = useState<{ title: string; composer: string; arranger?: string; confidence: number } | null>(null);
    const aiCameraInputRef = useRef<HTMLInputElement | null>(null);

    const setCreateAnother = (value: boolean) => {
        setCreateAnotherState(value);
        writeCreateAnother(value);
    };

    useEffect(() => {
        return () => {
            if (justSavedTimerRef.current !== null) {
                window.clearTimeout(justSavedTimerRef.current);
            }
        };
    }, []);

    const form = useForm<FormValues>({
        resolver: standardSchemaResolver(schema),
        defaultValues: FOLDER_DEFAULTS,
    });

    const firstPage = useFirstPage(form, files);

    const watchType = useWatch({ control: form.control, name: "type" });

    /* ------------------------------------------------------------------ */
    /* Reset helpers                                                       */
    /* ------------------------------------------------------------------ */

    const resetDispatch = () => {
        dispatch(setElementParentName(""));
        dispatch(setElementSelectedAuthorName(""));
    };

    const clearPages = () => {
        setFiles([]);
        setPagesError(null);
        created.current = null;
    };

    const closeAndResetForm = () => {
        if (justSavedTimerRef.current !== null) {
            window.clearTimeout(justSavedTimerRef.current);
            justSavedTimerRef.current = null;
        }
        setJustSaved(false);
        setOpen(false);
        clearPages();
        firstPage.forget();
        setPendingWikidata(null);
        setWikidataError(null);
        setAiSuggestion(null);
        setAiScanError(null);
        form.reset(FOLDER_DEFAULTS);
        resetDispatch();
    };

    const flashJustSaved = () => {
        setJustSaved(true);
        if (justSavedTimerRef.current !== null) {
            window.clearTimeout(justSavedTimerRef.current);
        }
        justSavedTimerRef.current = window.setTimeout(() => {
            setJustSaved(false);
            justSavedTimerRef.current = null;
        }, 1500);
    };

    const flashJustSavedFocus = () => {
        flashJustSaved();
        window.setTimeout(() => {
            nameInputRef.current?.focus();
            nameInputRef.current?.select();
        }, 0);
    };

    const handlePostSubmit = () => {
        clearPages();
        firstPage.keepAsOld();
        // AI / Wikidata state is per-piece — discard so the next entry
        // starts fresh and the next KI-Scan can re-prefill empty fields.
        setAiSuggestion(null);
        setAiScanError(null);
        setPendingWikidata(null);
        setWikidataError(null);

        if (createAnother) {
            flashJustSavedFocus();
            // Form-Werte bleiben unverändert — der Reset für AI-getriebene
            // neue Einträge passiert in triggerAIScan, sodass manuelle
            // Folge-Einträge (gleicher Komponist, ähnlicher Titel) ihre
            // Werte behalten dürfen.
            return;
        }

        closeAndResetForm();
    };

    /* ------------------------------------------------------------------ */
    /* Mutations                                                           */
    /* ------------------------------------------------------------------ */

    const updateCache = (data: FolderItem | NoteItem) => {
        queryClient.setQueryData(
            parentDecksQueryKey,
            (nodes: ElementItem[] = []) =>
                data.parent
                    ? addChild(data, nodes, data.parent.id)
                    : addAsParent(data, nodes)
        );
        // Belt + suspenders: if the optimistic setQueryData above doesn't
        // propagate (e.g. stale cache, race with another query, mobile
        // Safari being weird), an explicit invalidate forces a fresh
        // GET /v1/elements/parentDecks so the tree always reflects reality
        // after a save.
        queryClient.invalidateQueries({ queryKey: parentDecksQueryKey });
    };

    const createFolderMutation = useMutation<FolderItem, Error, FolderPostDto>(
        {
            mutationFn: createFolder,
            onSuccess: (data) => {
                updateCache(data);
                handlePostSubmit();
            },
        }
    );

    const showSaveError = (err: unknown) => {
        const e = err as Error & { response?: { status: number; data?: { error?: string } } };
        console.error("saving the piece failed:", e.response?.status, e.response?.data, err);
        const msg = e.response?.data?.error
            ?? (e.response?.status ? `Server-Fehler ${e.response.status}` : e.message);
        form.setError("name", { type: "manual", message: msg });
    };

    /** The piece first, then its pages. After a failure saving again goes on where it stopped. */
    const saveNote = async (note: NotePostDto) => {
        setIsSaving(true);
        setPagesError(null);
        try {
            const isNew = !created.current;
            created.current = isNew ? await createNote(note) : await updateNote(created.current!.id, note);
        } catch (err) {
            showSaveError(err);
            setIsSaving(false);
            return;
        }
        let saved = created.current;
        try {
            if (files.length > 0) saved = await uploadPages(saved.id, files);
        } catch (err) {
            console.error(err);
            setPagesError(`${t("sheetPages.savedWithout")} ${t(pagesProblem(err))}`);
            updateCache(saved);
            return;
        } finally {
            setIsSaving(false);
        }
        updateCache(saved);
        handlePostSubmit();
    };

    const isPending =
        createFolderMutation.isPending || isSaving;

    /* ------------------------------------------------------------------ */
    /* Wikidata external-pick flow                                         */
    /* ------------------------------------------------------------------ */

    // Picking a Wikidata entry only PRE-FILLS the form. The actual POST runs
    // on submit (see onSubmit). pendingWikidata acts as the "submit-via-
    // wikidata" flag — present means submit will POST /works/from-wikidata
    // instead of POST /elements/notes.
    const handleWikidataPick = (work: AutocompleteWork) => {
        setWikidataError(null);
        setPendingWikidata(work);
        form.setValue("name", work.name ?? "");
        if (work.description) {
            form.setValue("description", work.description);
        }
        if (work.composer?.name) {
            form.setValue("authorName", work.composer.name);
            dispatch(setElementSelectedAuthorName(work.composer.name));
        }
        if (work.arranger?.name) {
            form.setValue("arrangerName", work.arranger.name);
            form.setValue("arrangerId", "");
        }
    };

    // submitWikidataPick performs the actual POST. Called from onSubmit and
    // from the conflict-resolution buttons (which need to retry after a
    // PATCH or with forceNewAuthor=true).
    const submitWikidataPick = async (
        work: AutocompleteWork,
        opts: { forceNewAuthor?: boolean } = {},
    ) => {
        setWikidataError(null);
        const parentId = form.getValues("parentId");
        if (!parentId) {
            setWikidataError(t("wikidata.parentRequired") as string);
            return;
        }
        try {
            const result = await createWorkFromWikidata({
                wikidataId: work.wikidataId!,
                parentId,
                forceNewAuthor: opts.forceNewAuthor,
            });
            if ("conflict" in result) {
                setConflict(result.conflict);
                return;
            }
            created.current = result.note;
            setConflict(null);
            setPendingWikidata(null);
            // Wikidata knows neither arranger nor pages, and the form may have been changed.
            await completeWikidataNote(result.note, work);
        } catch (err) {
            console.error(err);
            const e = err as { response?: { status: number; data: { error?: string } } };
            if (e.response?.data?.error?.includes("Duplicate entry")) {
                setWikidataError(
                    t("wikidata.alreadyExists") as string,
                );
            } else {
                setWikidataError(t("wikidata.createFailed") as string);
            }
        }
    };

    const completeWikidataNote = async (note: NoteItem, work: AutocompleteWork) => {
        const values = form.getValues() as Extract<FormValues, { type: "note" }>;
        const sameComposer = !values.authorName || values.authorName === work.composer?.name;
        const authorId = sameComposer ? (note.author?.id ?? "") : values.authorId || await findOrCreateAuthorId(values.authorName);
        const sameDescription = !values.description || values.description === work.description;
        await submitNoteWithAuthorId(authorId, { ...values, description: sameDescription ? note.description : values.description });
    };

    const handleConflictLinkExisting = async (candidate: AutocompleteAuthor) => {
        if (!conflict || !pendingWikidata || !candidate.id) return;
        try {
            await axios.patch(`${apiURL}/v1/authors/${candidate.id}`, {
                name: candidate.name,
                extraInformation: "",
                wikidataId: conflict.incoming?.wikidataId,
                birthYear: conflict.incoming?.birthYear,
                deathYear: conflict.incoming?.deathYear,
            });
        } catch (err) {
            console.error(err);
            setWikidataError(t("wikidata.linkFailed") as string);
            return;
        }
        setConflict(null);
        submitWikidataPick(pendingWikidata);
    };

    const handleConflictCreateNew = () => {
        if (!pendingWikidata) return;
        setConflict(null);
        submitWikidataPick(pendingWikidata, { forceNewAuthor: true });
    };

    const handleConflictCancel = () => {
        setConflict(null);
        setPendingWikidata(null);
    };

    /* ------------------------------------------------------------------ */
    /* Submit                                                              */
    /* ------------------------------------------------------------------ */

    const onSubmit = async (values: FormValues) => {
        setPagesError(null);
        // Wikidata branch: short-circuit the normal create path. The backend
        // resolves the composer (and may return 409 -> conflict dialog).
        if (values.type === "note" && pendingWikidata) {
            await submitWikidataPick(pendingWikidata);
            return;
        }

        if (values.type === "folder") {
            createFolderMutation.mutate(values);
        } else {
            const normalizedAuthorName = normalizeAuthorName(values.authorName);
            if (!normalizedAuthorName) {
                form.setError("authorName", {
                    type: "manual",
                    message: t("fieldRequired") as string,
                });
                return;
            }

            // If the user already picked an author from the combobox, that
            // ID is authoritative — skip the name-based disambiguation
            // dance and submit directly.
            if (values.authorId) {
                submitNoteWithAuthorId(values.authorId, values);
                return;
            }

            // No explicit pick: look up all local authors with this exact
            // name. 0 -> create new. 1 -> reuse silently. 2+ -> ask which.
            let matches: Author[];
            try {
                matches = await findAllAuthorsByExactName(normalizedAuthorName);
            } catch (error) {
                console.error(error);
                form.setError("authorName", {
                    type: "manual",
                    message: t("authorResolveFailed") as string,
                });
                return;
            }

            if (matches.length > 1) {
                setAuthorDisambig({
                    name: normalizedAuthorName,
                    candidates: matches,
                    pendingValues: values,
                });
                return;
            }
            if (matches.length === 1) {
                submitNoteWithAuthorId(matches[0].id, values);
                return;
            }
            // No match: fall through to create-and-link.
            try {
                const newId = await findOrCreateAuthorId(normalizedAuthorName);
                submitNoteWithAuthorId(newId, values);
            } catch (error) {
                console.error(error);
                form.setError("authorName", {
                    type: "manual",
                    message: t("authorResolveFailed") as string,
                });
            }
        }
    };

    // Helper used by both onSubmit and the disambiguation dialog callbacks
    // so the mutation payload stays in one place.
    const submitNoteWithAuthorId = async (
        authorId: string,
        values: Extract<FormValues, { type: "note" }>,
    ) => {
        // Arranger is optional: an explicit combobox pick wins, a free-typed
        // name is resolved (or created) like the composer, empty means none.
        let arrangerId = values.arrangerId || undefined;
        const arrangerName = normalizeAuthorName(values.arrangerName ?? "");
        if (!arrangerId && arrangerName) {
            try {
                arrangerId = await findOrCreateAuthorId(arrangerName);
            } catch (error) {
                console.error(error);
                form.setError("arrangerName", {
                    type: "manual",
                    message: t("authorResolveFailed") as string,
                });
                return;
            }
        }
        await saveNote({
            name: values.name,
            description: values.description ?? "",
            numberOfPages: values.numberOfPages,
            parentId: values.parentId,
            authorId,
            arrangerId,
        });
    };

    const handleDisambigPickExisting = (author: Author) => {
        if (!authorDisambig) return;
        const { pendingValues } = authorDisambig;
        setAuthorDisambig(null);
        submitNoteWithAuthorId(author.id, pendingValues);
    };

    const handleDisambigCreateNew = async () => {
        if (!authorDisambig) return;
        const { name, pendingValues } = authorDisambig;
        setAuthorDisambig(null);
        try {
            // POST directly so we get back a fresh ID for the new same-name
            // author — findOrCreateAuthorId would just hand us one of the
            // existing ones again.
            const resp = await axios.post<Author>(`${apiURL}/v1/authors`, {
                name,
                extraInformation: "",
            });
            if (!resp.data?.id) {
                form.setError("authorName", {
                    type: "manual",
                    message: t("authorResolveFailed") as string,
                });
                return;
            }
            submitNoteWithAuthorId(resp.data.id, pendingValues);
        } catch (error) {
            console.error(error);
            form.setError("authorName", {
                type: "manual",
                message: t("authorResolveFailed") as string,
            });
        }
    };

    const handleDisambigCancel = () => {
        setAuthorDisambig(null);
    };

    /* ------------------------------------------------------------------ */
    /* Camera / OCR                                                        */
    /* ------------------------------------------------------------------ */

    const triggerAIScan = () => {
        setAiScanError(null);
        setAiSuggestion(null);
        setPendingWikidata(null);
        setWikidataError(null);
        // Clearing piece-specific fields now means the AI's identification
        // is what populates them — no fighting with stale values from a
        // previous entry. Pages + parent folder are kept because they're
        // usually the same for a batch of notes the user is digitising.
        const current = form.getValues();
        if (current.type === "note") {
            form.reset({
                type: "note",
                name: "",
                description: "",
                numberOfPages: current.numberOfPages,
                authorId: "",
                authorName: "",
                arrangerId: "",
                arrangerName: "",
                parentId: current.parentId,
                extraInformation: "",
            });
            dispatch(setElementSelectedAuthorName(""));
        }
        // The first page is what the AI has to look at; without one it is photographed now.
        if (files.length > 0) void identifyWithAI(files[0]);
        else aiCameraInputRef.current?.click();
    };

    // After the user picks a photo for AI identification, compress it, send
    // it to /v1/ai/identify-music, pre-fill name + author, and then nudge
    // the WorkAutocomplete to look up the title in Wikidata. The user still
    // confirms with the regular Save button.
    const handleAIScanFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];
        // Reset the input so the same file can be picked again later.
        if (event.target) event.target.value = "";
        if (!file) return;
        setFiles([file]);
        await identifyWithAI(file);
    };

    const identifyWithAI = async (file: File) => {
        setIsAIScanning(true);
        setAiScanError(null);
        try {
            const { base64, mimeType } = await compressImageForAI(await firstPageOf(file));
            const id = await identifyMusicFromImage({ imageBase64: base64, mimeType });
            setAiSuggestion({ title: id.title, composer: id.composer, arranger: id.arranger, confidence: id.confidence });

            // Pre-fill form fields. Don't overwrite anything the user already typed.
            // User reviews fields anyway, so even low-confidence guesses are
            // useful as a starting point.
            const cur = form.getValues() as Extract<FormValues, { type: "note" }>;
            if (!cur.name && id.title) {
                form.setValue("name", id.title, { shouldDirty: true });
            }
            if (!cur.authorName && id.composer) {
                form.setValue("authorName", id.composer, {
                    shouldDirty: true,
                    shouldValidate: true,
                });
                form.setValue("authorId", "", { shouldDirty: true });
                dispatch(setElementSelectedAuthorName(id.composer));
            }
            if (!cur.arrangerName && id.arranger) {
                form.setValue("arrangerName", id.arranger, { shouldDirty: true });
                form.setValue("arrangerId", "", { shouldDirty: true });
            }
            if (id.notes) {
                const existing = cur.description ?? "";
                const next = existing
                    ? `${existing}\n\n${id.notes}`
                    : id.notes;
                form.setValue("description", next, { shouldDirty: true });
            }
        } catch (err) {
            console.error(err);
            const e = err as { response?: { status: number; data?: { error?: string } } };
            if (e.response?.status === 503) {
                setAiScanError(t("ai.notConfigured") as string);
            } else if (e.response?.status === 402) {
                setAiScanError(t("ai.noBudget") as string);
            } else if (e.response?.status === 502) {
                setAiScanError(t("ai.upstreamError") as string);
            } else {
                setAiScanError(t("ai.scanFailed") as string);
            }
        } finally {
            setIsAIScanning(false);
        }
    };

    /* ------------------------------------------------------------------ */
    /* Render                                                              */
    /* ------------------------------------------------------------------ */

    return (
        <Dialog
            open={open}
            onOpenChange={(nextOpen) => {
                if (!nextOpen) {
                    closeAndResetForm();
                    return;
                }
                setOpen(nextOpen);
            }}
        >
            <DialogTrigger render={<Button />}>
                <PlusIcon />
                {t("sheets.add")}
            </DialogTrigger>

            <DialogContent>
                <DialogTitle className="border-b pb-3">
                    {t("folderPage.create")}
                </DialogTitle>

                <Form {...form}>
                    <form
                        onSubmit={form.handleSubmit(onSubmit)}
                        className="space-y-8"
                    >
                        {/* TYPE */}
                        <FormField
                            control={form.control}
                            name="type"
                            render={({ field }) => (
                                <FormItem>
                                    <FormControl>
                                        <RadioGroup
                                            value={field.value}
                                            onValueChange={field.onChange}
                                            className="grid grid-cols-2 gap-4"
                                        >
                                            <div className="flex items-center gap-2">
                                                <RadioGroupItem
                                                    value="folder"
                                                    id="folder"
                                                />
                                                <Label htmlFor="folder">
                                                    Ordner
                                                </Label>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <RadioGroupItem
                                                    value="note"
                                                    id="note"
                                                />
                                                <Label htmlFor="note">
                                                    {t("note")}
                                                </Label>
                                            </div>
                                        </RadioGroup>
                                    </FormControl>
                                </FormItem>
                            )}
                        />

                        {/* NAME */}
                        <FormField
                            control={form.control}
                            name="name"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t(watchType === "note" ? "title" : "name")}</FormLabel>
                                    <FormControl>
                                        {watchType === "note" ? (
                                            <WorkAutocompleteInput
                                                value={field.value ?? ""}
                                                onChange={(v) => {
                                                    field.onChange(v);
                                                    // User edited the name after picking a
                                                    // Wikidata entry — drop the pick so submit
                                                    // takes the normal create path.
                                                    if (pendingWikidata && v !== pendingWikidata.name) {
                                                        setPendingWikidata(null);
                                                    }
                                                }}
                                                onPickLocal={(w) => {
                                                    // Local hit: fill name + author from
                                                    // composer if present. Don't auto-submit.
                                                    form.setValue("name", w.name ?? "");
                                                    if (w.composer) {
                                                        if (w.composer.id) {
                                                            form.setValue("authorId", w.composer.id);
                                                        }
                                                        if (w.composer.name) {
                                                            form.setValue("authorName", w.composer.name);
                                                            dispatch(setElementSelectedAuthorName(w.composer.name));
                                                        }
                                                    }
                                                }}
                                                onPickExternal={(w) => handleWikidataPick(w)}
                                                placeholder={t("workAutocomplete.placeholder")}
                                            />
                                        ) : (
                                            <Input
                                                {...field}
                                                ref={(el) => {
                                                    field.ref(el);
                                                    nameInputRef.current = el;
                                                }}
                                            />
                                        )}
                                    </FormControl>
                                    {wikidataError && watchType === "note" && (
                                        <p className="text-sm text-destructive">
                                            {wikidataError}
                                        </p>
                                    )}
                                    <FormMessage />
                                </FormItem>
                            )}
                        />

                        {/* DESCRIPTION */}
                        <FormField
                            control={form.control}
                            name="description"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t("description")}</FormLabel>
                                    <FormControl>
                                        <textarea
                                            value={field.value}
                                            onChange={field.onChange}
                                            className="min-h-24 w-full resize-y rounded-lg border border-input bg-card px-3 py-2 text-sm"
                                        />
                                    </FormControl>
                                </FormItem>
                            )}
                        />

                        {/* NOTE ONLY */}
                        {watchType === "note" && (
                            <>
                                <FormField
                                    control={form.control}
                                    name="numberOfPages"
                                    render={({ field }) => (
                                        <FormItem>
                                            <FormLabel>
                                                {t("numberOfPages")}
                                            </FormLabel>
                                            <FormControl>
                                                <Input
                                                    type="number"
                                                    min={1}
                                                    {...field}
                                                    value={field.value || ""}
                                                    onChange={(e) => field.onChange(e.target.valueAsNumber || 0)}
                                                />
                                            </FormControl>
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />

                                <div className="space-y-2 rounded-md border p-3">
                                    <div className="text-sm font-medium">{t("sheetPages.title")}</div>
                                    <div className="text-muted-foreground text-xs">{t("sheetPages.hint")}</div>
                                    <SheetFilesPicker files={files} onChange={setFiles} disabled={isPending} />
                                    {firstPage.reading && (
                                        <p role="status" className="text-muted-foreground flex items-center gap-2 text-sm">
                                            <Loader className="size-4 animate-spin" />
                                            {t("sheetPages.reading")}
                                        </p>
                                    )}
                                    {firstPage.problem && <p role="status" className="text-sm">{t(firstPage.problem)}</p>}
                                    <input
                                        ref={aiCameraInputRef}
                                        type="file"
                                        accept="image/*"
                                        capture="environment"
                                        className="hidden"
                                        onChange={handleAIScanFileChange}
                                    />
                                    <Button
                                        type="button"
                                        variant="outline"
                                        onClick={triggerAIScan}
                                        disabled={firstPage.reading || isAIScanning}
                                        className="w-full"
                                    >
                                        {isAIScanning ? (
                                            <>
                                                <Loader className="mr-2 animate-spin" />
                                                {t("ai.scanning")}
                                            </>
                                        ) : (
                                            <>
                                                <Sparkles className="mr-2" />
                                                {t("ai.scanWithCamera")}
                                            </>
                                        )}
                                    </Button>
                                    {aiScanError && (
                                        <p className="text-sm text-destructive">
                                            {aiScanError}
                                        </p>
                                    )}
                                    {aiSuggestion && !aiScanError && (
                                        <div className={`rounded-md px-3 py-2 text-xs ${aiSuggestion.confidence < 0.4 ? "bg-amber-50 dark:bg-amber-950/30" : "bg-muted/50"}`}>
                                            <div className="font-medium">
                                                {t("ai.suggestion")} ({Math.round(aiSuggestion.confidence * 100)}%)
                                            </div>
                                            <div>{aiSuggestion.title}{aiSuggestion.composer && <> · {aiSuggestion.composer}</>}{aiSuggestion.arranger && <> (arr. {aiSuggestion.arranger})</>}</div>
                                            <div className="mt-1 text-muted-foreground">
                                                {aiSuggestion.confidence < 0.4
                                                    ? t("ai.lowConfidenceHint")
                                                    : t("ai.suggestionHint")}
                                            </div>
                                        </div>
                                    )}
                                </div>

                                <FormField
                                    control={form.control}
                                    name="extraInformation"
                                    render={({ field }) => (
                                        <FormItem>
                                            <FormLabel>
                                                {t("extraInformation")}
                                            </FormLabel>
                                            <FormControl>
                                                <Input {...field} />
                                            </FormControl>
                                        </FormItem>
                                    )}
                                />
                            </>
                        )}

                        <ParentFolderSearchBar />

                        {watchType === "note" && (
                            <div className="space-y-1">
                                <NoteAuthorCreateSearchBar />
                                <Button
                                    type="button"
                                    variant="link"
                                    size="sm"
                                    className="h-auto px-0 text-xs"
                                    onClick={() => setAuthorCreateOpen(true)}
                                >
                                    + {t("authorCreate.inline")}
                                </Button>
                                <NoteAuthorCreateSearchBar
                                    idField="arrangerId"
                                    nameField="arrangerName"
                                    labelKey="arranger"
                                    syncRedux={false}
                                />
                            </div>
                        )}

                        {pagesError && <p role="alert" className="text-destructive text-sm">{pagesError}</p>}

                        <DialogFooter className="sm:justify-between">
                            <label className="flex items-center gap-2 text-sm">
                                <Checkbox
                                    checked={createAnother}
                                    onCheckedChange={(checked) => setCreateAnother(checked === true)}
                                />
                                {t("folderPage.createAnother")}
                            </label>

                            <div className="flex gap-2">
                                <DialogClose
                                    render={
                                        <Button
                                            type="button"
                                            variant="secondary"
                                            onClick={closeAndResetForm}
                                        />
                                    }
                                >
                                    {t("cancel")}
                                </DialogClose>

                                <Button type="submit" disabled={isPending}>
                                    {isPending && (
                                        <Loader className="mr-2 animate-spin" />
                                    )}
                                    {justSaved ? "✓ Gespeichert" : t("save")}
                                </Button>
                            </div>
                        </DialogFooter>
                    </form>
                </Form>
            </DialogContent>
            <AuthorConflictDialog
                conflict={conflict}
                onLinkExisting={handleConflictLinkExisting}
                onCreateNew={handleConflictCreateNew}
                onCancel={handleConflictCancel}
            />
            <InlineAuthorCreateDialog
                open={authorCreateOpen}
                onOpenChange={setAuthorCreateOpen}
                initialName={form.getValues("type") === "note" ? (form.getValues("authorName") ?? "") : ""}
                onCreated={(author) => {
                    form.setValue("authorId", author.id, { shouldDirty: true, shouldValidate: true });
                    form.setValue("authorName", author.name, { shouldDirty: true, shouldValidate: true });
                    dispatch(setElementSelectedAuthorName(author.name));
                }}
            />
            <AuthorDisambiguationDialog
                name={authorDisambig?.name ?? null}
                candidates={authorDisambig?.candidates ?? []}
                onPickExisting={handleDisambigPickExisting}
                onCreateNew={handleDisambigCreateNew}
                onCancel={handleDisambigCancel}
            />
        </Dialog>
    );
}

