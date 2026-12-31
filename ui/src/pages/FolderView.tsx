import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Folder, Loader2 } from "lucide-react";
import { $api } from "@/src/api/client";
import { TreeElement, useMoveElement } from "@/src/components/Tree";
import { FileUploadModal } from "@/src/components/modals/FileUploadModal";
import { CreateFolderOrNote } from "@/src/components/CreateFolderOrNote";
import { cn } from "@/src/lib/utils";

export const FolderView = () => {
    const { t } = useTranslation();
    const moveElement = useMoveElement();
    const [selectedId, setSelectedId] = useState<string | null>(null);
    const { data, isLoading } = $api.useQuery("get", "/v1/elements/parentDecks", undefined, {
        staleTime: 1000 * 60 * 10,
        refetchOnMount: false,
    });

    if (isLoading || !data) {
        return <Loader2 className="text-muted-foreground mx-auto my-16 size-8 animate-spin" />;
    }

    // The selected folder may have been deleted or moved into another one.
    const selected = data.find((folder) => folder.id === selectedId) ?? data[0];

    return (
        <div className="space-y-5">
            <div className="flex justify-end">
                <CreateFolderOrNote />
            </div>
            <FileUploadModal />
            {!selected ? (
                <p className="text-muted-foreground py-8 text-center">{t("sheets.emptyFolders")}</p>
            ) : (
                <div className="grid grid-cols-1 gap-5 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-8">
                    <ul
                        aria-label={t("sheets.rootFolders")}
                        className="-mx-4 flex gap-2 overflow-x-auto px-4 [scrollbar-width:none] md:mx-0 md:block md:space-y-0.5 md:px-0"
                    >
                        {data.map((folder) => (
                            <li key={folder.id} className="shrink-0">
                                <button
                                    type="button"
                                    aria-current={folder.id === selected.id ? "true" : undefined}
                                    onClick={() => setSelectedId(folder.id)}
                                    // Dropping a piece on a folder here moves it, like in the tree.
                                    onDragOver={(e) => e.preventDefault()}
                                    onDrop={(e) => {
                                        e.preventDefault();
                                        const element = JSON.parse(e.dataTransfer.getData("id") || "null");
                                        if (element && element.id !== folder.id) moveElement(element, folder.id);
                                    }}
                                    className={cn(
                                        "focus-visible:ring-ring flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-lg px-3 text-left outline-none focus-visible:ring-2",
                                        folder.id === selected.id
                                            ? "bg-accent text-accent-foreground font-bold"
                                            : "hover:bg-accent/60 bg-card md:bg-transparent",
                                    )}
                                >
                                    <Folder className="size-5 shrink-0" />
                                    <span className="max-w-52 truncate">{folder.name}</span>
                                </button>
                            </li>
                        ))}
                    </ul>
                    <TreeElement key={selected.id} data={[selected]} defaultOpen />
                </div>
            )}
        </div>
    );
};
