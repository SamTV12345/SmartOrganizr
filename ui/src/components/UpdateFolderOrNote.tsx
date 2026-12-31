import React, { useEffect, useState } from "react";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import { z } from "zod";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader } from "lucide-react";

import { standardSchemaResolver } from "@hookform/resolvers/standard-schema";

import { apiURL } from "@/src/Keycloak";
import { Button } from "@/components/ui/button";
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogFooter,
    DialogTitle,
    DialogTrigger,
} from "@/components/ui/dialog";
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import {
    Form,
    FormControl,
    FormField,
    FormItem,
    FormLabel,
    FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";

import { cn } from "./NavigationButton";
import { Page } from "@/src/models/Page";
import { FolderEmbeddedContainer } from "@/src/models/FolderEmbeddedContainer";
import { FolderItem, FolderPostDto } from "@/src/models/Folder";
import { NoteItem, NotePutDto } from "@/src/models/NoteItem";
import { AuthorEmbeddedContainer } from "@/src/models/AuthorEmbeddedContainer";
import {
    ElementItem,
    isFolder,
} from "@/src/models/ElementItem";
import {
    replaceElement,
} from "@/src/utils/ElementUtils";
import {
    findOrCreateAuthorId,
    normalizeAuthorName,
} from "@/src/components/CreateFolderOrNote";
import { NoteAuthorCreateSearchBar } from "@/src/components/searchBars/NoteAuthorCreateSearchBar";

/* ------------------------------------------------------------------ */
/* Props                                                              */
/* ------------------------------------------------------------------ */

export type UpdateFolderOrNoteProps = {
    element: ElementItem;
    trigger: React.ReactNode;
    onDelete: (elementId: string) => void;
};

/* ------------------------------------------------------------------ */
/* Component                                                          */
/* ------------------------------------------------------------------ */

export function UpdateFolderOrNote({
                                       element,
                                       trigger,
                                       onDelete,
                                   }: UpdateFolderOrNoteProps) {
    const { t } = useTranslation();
    const queryClient = useQueryClient();
    const [open, setOpen] = useState(false);

    /* ------------------------------------------------------------------ */
    /* Zod 4 schemas                                                      */
    /* ------------------------------------------------------------------ */

    const folderSchema = z.object({
        type: z.literal("folder"),
        name: z.string().min(1, { message: t("fieldRequired")! }),
        description: z.string(),
        parentId: z.string().optional(),
    });

    const noteSchema = z.object({
        type: z.literal("note"),
        name: z.string().min(1, { message: t("fieldRequired")! }),
        description: z.string(),
        numberOfPages: z.number(),
        authorId: z.string().optional(),
        // Picking someone fills the id; a typed name is looked up or created on saving.
        authorName: z.string().trim().min(1, { message: t("fieldRequired")! }),
        arrangerId: z.string().optional(),
        arrangerName: z.string().optional(),
        parentId: z.string()
    });

    const schema = z.discriminatedUnion("type", [
        folderSchema,
        noteSchema,
    ]);

    type FormValues = z.infer<typeof schema>;

    /* ------------------------------------------------------------------ */
    /* Default values mapper (IMPORTANT)                                  */
    /* ------------------------------------------------------------------ */
    const form = useForm<FormValues>({
        resolver: standardSchemaResolver(schema)
    });

    useEffect(() => {
        if (element.type === "folder") {
            form.reset({
                type: "folder",
                name: element.name ?? "",
                description: element.description ?? "",
                parentId: element.parent?.id ?? "",
            });
        } else {
            form.reset({
                type: "note",
                name: element.name ?? "",
                description: element.description ?? "",
                numberOfPages: element.numberOfPages ?? 0,
                authorId: element.author?.id ?? "",
                authorName: element.author?.name ?? "",
                arrangerId: element.arranger?.id ?? "",
                arrangerName: element.arranger?.name ?? "",
                parentId: element.parent?.id ?? ""
            });
        }
    }, [element, form, open]);


    /* ------------------------------------------------------------------ */
    /* React Hook Form                                                    */
    /* ------------------------------------------------------------------ */



    /* ------------------------------------------------------------------ */
    /* Delete                                                            */
    /* ------------------------------------------------------------------ */

    const deleteElement = async () => {
        await axios.delete(`${apiURL}/v1/elements/${element.id}`);
    };

    const deleteMutation = useMutation({
        mutationFn: deleteElement,
        onSuccess: () => onDelete(element.id),
    });

    /* ------------------------------------------------------------------ */
    /* Update API                                                         */
    /* ------------------------------------------------------------------ */

    const updateFolder = async (folder: FolderPostDto) => {
        const response = await axios.patch(
            `${apiURL}/v1/elements/folders/${element.id}`,
            folder
        );
        return response.data;
    };

    const updateNote = async (note: NotePutDto) => {
        const response = await axios.patch(
            `${apiURL}/v1/elements/notes/${element.id}`,
            note
        );
        return response.data;
    };

    const updateFolderMutation = useMutation<
        FolderItem,
        Error,
        FolderPostDto
    >({
        mutationFn: updateFolder,
        onSuccess: (data) => {
            queryClient.setQueryData(
                parentDecksQueryKey,
                (nodes: ElementItem[] = []) =>
                    replaceElement(data, nodes)
            );
            setOpen(false);
            void queryClient.invalidateQueries({ queryKey: ["get", "/v1/elements/notes/{noteId}"] });
        },
    });

    const updateNoteMutation = useMutation<
        NoteItem,
        Error,
        NotePutDto
    >({
        mutationFn: updateNote,
        onSuccess: (data) => {
            queryClient.setQueryData(
                parentDecksQueryKey,
                (nodes: ElementItem[] = []) =>
                    replaceElement(data, nodes)
            );
            setOpen(false);
            void queryClient.invalidateQueries({ queryKey: ["get", "/v1/elements/notes/{noteId}"] });
        },
    });

    /* ------------------------------------------------------------------ */
    /* Submit                                                             */
    /* ------------------------------------------------------------------ */

    /** Id of the picked or typed person, "" for nobody, null if the lookup failed. */
    const resolvePerson = async (id: string | undefined, typed: string | undefined, field: "authorName" | "arrangerName") => {
        const name = normalizeAuthorName(typed ?? "");
        if (id || !name) return id ?? "";
        try {
            return await findOrCreateAuthorId(name);
        } catch (error) {
            console.error(error);
            form.setError(field, { type: "manual", message: t("authorResolveFailed") });
            return null;
        }
    };

    const onSubmit = async (values: FormValues) => {
        if (values.type === "folder") {
            updateFolderMutation.mutate({
                name: values.name,
                description: values.description,
                parentId: values.parentId,
            });
        } else {
            const authorId = await resolvePerson(values.authorId, values.authorName, "authorName");
            // The arranger is optional: an empty field removes them.
            const arrangerId = await resolvePerson(values.arrangerId, values.arrangerName, "arrangerName");
            if (authorId === null || arrangerId === null) return;
            updateNoteMutation.mutate({
                name: values.name,
                description: values.description,
                numberOfPages: values.numberOfPages,
                authorId,
                arrangerId,
                parentId: values.parentId,
            });
        }
    };

    /* ------------------------------------------------------------------ */
    /* Render                                                             */
    /* ------------------------------------------------------------------ */

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={trigger as React.ReactElement} />

            <DialogContent className="max-h-[90dvh] overflow-y-auto">
                <DialogTitle className="border-b pb-3">
                    {t(element.type === "folder" ? "folderPage.editFolder" : "folderPage.editNote")}
                </DialogTitle>

                <Form {...form}>
                    <form
                        onSubmit={form.handleSubmit(onSubmit)}
                        className="space-y-5"
                    >
                        <FormField
                            control={form.control}
                            name="name"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t("title")}</FormLabel>
                                    <FormControl>
                                        <Input {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />

                        <FormField
                            control={form.control}
                            name="description"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t("description")}</FormLabel>
                                    <FormControl>
                                        <Input {...field} />
                                    </FormControl>
                                </FormItem>
                            )}
                        />

                        {element.type === "note" && (
                            <>
                                <NoteAuthorCreateSearchBar syncRedux={false} />
                                <NoteAuthorCreateSearchBar
                                    idField="arrangerId"
                                    nameField="arrangerName"
                                    labelKey="arranger"
                                    syncRedux={false}
                                />
                                <FormField
                                    control={form.control}
                                    name="numberOfPages"
                                    render={({ field }) => (
                                        <FormItem>
                                            <FormLabel>{t("numberOfPages")}</FormLabel>
                                            <FormControl>
                                                <Input
                                                    type="number"
                                                    min={0}
                                                    {...field}
                                                    onChange={(event) => field.onChange(event.target.valueAsNumber || 0)}
                                                />
                                            </FormControl>
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />
                            </>
                        )}

                        {(updateFolderMutation.isError || updateNoteMutation.isError) && (
                            <p role="alert" className="text-destructive text-sm">{t("authorPage.saveFailed")}</p>
                        )}
                        <DialogFooter>
                            {isFolder(element) && (
                                <AlertDialog>
                                    <AlertDialogTrigger
                                        render={
                                            <Button
                                                type="button"
                                                variant="destructive"
                                                disabled={deleteMutation.isPending}
                                            />
                                        }
                                    >
                                        {deleteMutation.isPending && (
                                            <Loader className="mr-2 animate-spin" />
                                        )}
                                        {t("deleteFolder")}
                                    </AlertDialogTrigger>
                                    <AlertDialogContent>
                                        <AlertDialogHeader>
                                            <AlertDialogTitle>
                                                {t("are-you-sure")}
                                            </AlertDialogTitle>
                                            <AlertDialogDescription>
                                                {t("are-you-sure-folder-description")}
                                            </AlertDialogDescription>
                                        </AlertDialogHeader>
                                        <AlertDialogFooter>
                                            <AlertDialogCancel>
                                                {t("cancel")}
                                            </AlertDialogCancel>
                                            <AlertDialogAction
                                                className="bg-destructive text-background hover:bg-destructive/90"
                                                onClick={() => {
                                                    deleteMutation.mutate();
                                                }}
                                            >
                                                {t("continue")}
                                            </AlertDialogAction>
                                        </AlertDialogFooter>
                                    </AlertDialogContent>
                                </AlertDialog>
                            )}
                            <DialogClose render={<Button variant="secondary" />}>
                                {t("cancel")}
                            </DialogClose>

                            <Button type="submit" disabled={updateFolderMutation.isPending || updateNoteMutation.isPending}>
                                {(updateFolderMutation.isPending ||
                                    updateNoteMutation.isPending) && (
                                    <Loader className="mr-2 animate-spin" />
                                )}
                                {t("save")}
                            </Button>
                        </DialogFooter>
                    </form>
                </Form>
            </DialogContent>
        </Dialog>
    );
}
