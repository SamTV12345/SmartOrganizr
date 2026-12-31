import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Trash2 } from "lucide-react";
import { useTranslation } from "react-i18next";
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
import { Button } from "@/components/ui/button";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import { apiURL } from "@/src/Keycloak";
import type { ElementItem } from "@/src/models/ElementItem";
import { deleteChild } from "@/src/utils/ElementUtils";

type Props = {
    element: { id: string; name?: string; type: "folder" | "note" };
    onDeleted?: () => void;
};

/** Deletes a folder or a piece after asking, and takes it out of the folder tree. */
export const DeleteElementButton = ({ element, onDeleted }: Props) => {
    const { t } = useTranslation();
    const queryClient = useQueryClient();
    const remove = useMutation({
        mutationFn: () => axios.delete(`${apiURL}/v1/elements/${element.id}`),
        onSuccess: () => {
            queryClient.setQueryData(parentDecksQueryKey, (nodes?: ElementItem[]) => nodes && deleteChild(element.id, nodes));
            onDeleted?.();
            // Its neighbours and the concerts it was in have changed as well.
            void queryClient.invalidateQueries({ queryKey: ["get", "/v1/elements/notes/{noteId}"], refetchType: "none" });
            void queryClient.invalidateQueries({ queryKey: ["get", "/v1/concerts"] });
            void queryClient.invalidateQueries({ queryKey: ["get", "/v1/concerts/{concertId}"] });
        },
    });
    const isFolder = element.type === "folder";
    const label = t(isFolder ? "deleteFolder" : "folderPage.deleteNote");

    return (
        <>
            <AlertDialog>
                <AlertDialogTrigger render={<Button type="button" variant="destructive" disabled={remove.isPending} />}>
                    <Trash2 className="mr-2 size-4" />
                    {label}
                </AlertDialogTrigger>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>{t("folderPage.deleteConfirm", { name: element.name })}</AlertDialogTitle>
                        <AlertDialogDescription>
                            {t(isFolder ? "are-you-sure-folder-description" : "folderPage.deleteNoteHint")}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                        <AlertDialogAction
                            className="bg-destructive text-background hover:bg-destructive/90"
                            onClick={() => remove.mutate()}
                        >
                            {label}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
            {remove.isError && (
                <p role="alert" className="text-destructive text-sm">
                    {t("folderPage.deleteFailed")}
                </p>
            )}
        </>
    );
};
