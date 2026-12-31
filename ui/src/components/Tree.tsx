import React, { ReactNode, useCallback, useEffect, useMemo, useRef, useState } from "react";
import "./Tree.css";
import { Link, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useQueryClient } from "@tanstack/react-query";
import { ChevronRight, ClipboardCheck, Copy, Eye, FileMusic, Folder, Pencil, Upload } from "lucide-react";
import { ElementItem, isFolder, isNote } from "../models/ElementItem";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import { useAppDispatch } from "../store/hooks";
import { apiURL } from "../Keycloak";
import { setNotePDFUploadOpen, setSelectedFolder } from "../ModalSlice";
import { addChild, deleteChild, handleNewElements, traverseTree } from "../utils/ElementUtils";
import { UpdateFolderOrNote } from "@/src/components/UpdateFolderOrNote";
import { FolderItem } from "@/src/models/Folder";
import type { NoteItem } from "@/src/models/NoteItem";
import { useOnlineStatus } from "@/src/offline/useOnlineStatus";
import { cn } from "@/src/lib/utils";

export type TreeData = ElementItem;

/** `elements` is missing until the content has been fetched. */
type LoadableFolder = FolderItem & { elements?: ElementItem[] };

/** Moves a folder or piece into another folder, on the server and in the cache. */
export const useMoveElement = () => {
    const queryClient = useQueryClient();
    return (element: TreeData, folderId: string) => {
        axios
            .patch(apiURL + `/v1/elements/${element.id}/${folderId}`)
            .then(() => {
                queryClient.setQueryData(parentDecksQueryKey, (folders: ElementItem[] = []) =>
                    addChild(element, deleteChild(element.id, folders), folderId)
                );
            })
            .catch((error) => {
                console.log(error);
            });
    };
};

const collectFolderIds = (nodes: ElementItem[]): string[] => {
    const ids: string[] = [];
    for (const node of nodes) {
        if (node.type === "folder") {
            ids.push(node.id);
            ids.push(...collectFolderIds(node.elements ?? []));
        }
    }
    return ids;
};

interface TreeProps {
    data: TreeData[];
    /** Start with the given folders expanded. */
    defaultOpen?: boolean;
}

/** Folders with their content; a folder fetches its children the first time it is open. */
export const TreeElement = ({ data, defaultOpen = false }: TreeProps) => {
    const { t } = useTranslation();
    const queryClient = useQueryClient();
    const [expandedIds, setExpandedIds] = useState<Set<string>>(
        () => new Set(defaultOpen ? data.map((element) => element.id) : [])
    );
    const [failedIds, setFailedIds] = useState<Set<string>>(new Set());
    const loadingIds = useRef(new Set<string>());
    const allKnownFolderIds = useMemo(() => collectFolderIds(data), [data]);

    const loadChildren = useCallback(
        async (folder: FolderItem) => {
            if (loadingIds.current.has(folder.id)) return;
            loadingIds.current.add(folder.id);
            try {
                const response = await axios.get<ElementItem[]>(`${apiURL}/v1/elements/${folder.id}/children`);
                const loaded = { ...folder, elements: handleNewElements(folder, response.data) };
                queryClient.setQueryData(parentDecksQueryKey, (nodes: ElementItem[] = []) => traverseTree(loaded, nodes));
                setFailedIds((ids) => new Set([...ids].filter((id) => id !== folder.id)));
            } catch (error) {
                console.error(error);
                setFailedIds((ids) => new Set(ids).add(folder.id));
            } finally {
                loadingIds.current.delete(folder.id);
            }
        },
        [queryClient]
    );

    const toggle = (id: string) =>
        setExpandedIds((ids) => {
            const next = new Set(ids);
            if (!next.delete(id)) next.add(id);
            return next;
        });

    return (
        <div className="tree-shell">
            <div className="tree-toolbar">
                <button type="button" className="tree-toolbar-button" onClick={() => setExpandedIds(new Set(allKnownFolderIds))}>
                    {t("folderPage.expandAll")}
                </button>
                <button type="button" className="tree-toolbar-button" onClick={() => setExpandedIds(new Set())}>
                    {t("folderPage.collapseAll")}
                </button>
            </div>
            <div className="tree-scroll-container">
                <ul className="d-tree-container">
                    {data.map((element) => (
                        <TreeNode
                            key={element.id}
                            element={element}
                            depth={0}
                            expandedIds={expandedIds}
                            failedIds={failedIds}
                            onToggle={toggle}
                            onLoad={loadChildren}
                        />
                    ))}
                </ul>
            </div>
        </div>
    );
};

type TreeNodeProps = {
    element: ElementItem;
    depth: number;
    expandedIds: Set<string>;
    failedIds: Set<string>;
    onToggle: (id: string) => void;
    onLoad: (folder: FolderItem) => void;
};

const TreeNode = ({ element, ...tree }: TreeNodeProps) => {
    const { depth, expandedIds, onToggle } = tree;
    const { t } = useTranslation();
    const moveElement = useMoveElement();
    const folder = isFolder(element);
    const isExpanded = folder && expandedIds.has(element.id);

    return (
        <li className="d-tree-node" style={{ "--depth": depth } as React.CSSProperties}>
            <div
                className={cn("tree-row", folder && "tree-row-folder")}
                draggable
                onDragStart={(e) => e.dataTransfer.setData("id", JSON.stringify(element))}
                onDragOver={(e) => folder && e.preventDefault()}
                onDrop={(e) => {
                    e.preventDefault();
                    const dragged = JSON.parse(e.dataTransfer.getData("id") || "null") as TreeData | null;
                    if (folder && dragged && dragged.id !== element.id) moveElement(dragged, element.id);
                }}
                onClick={() => folder && onToggle(element.id)}
            >
                {folder && (
                    <button
                        type="button"
                        className={cn("tree-toggle", isExpanded && "active")}
                        aria-expanded={isExpanded}
                        aria-label={t("folderPage.toggle", { name: element.name })}
                        onClick={(e) => {
                            e.stopPropagation();
                            onToggle(element.id);
                        }}
                    >
                        <ChevronRight className="size-4" />
                    </button>
                )}
                <div className="tree-label">
                    {folder ? <Folder className="size-5 shrink-0" /> : <FileMusic className="size-5 shrink-0" />}
                    <div className="min-w-0">
                        {isNote(element) ? <NoteLabel note={element} /> : <span className="tree-name">{element.name}</span>}
                    </div>
                </div>
                <div className="tree-actions" onClick={(e) => e.stopPropagation()}>
                    <EditAction element={element} />
                    {isNote(element) ? <NoteActions note={element} /> : <FolderActions folder={element} />}
                </div>
            </div>
            {isExpanded && <FolderContent folder={element} {...tree} />}
        </li>
    );
};

/** Title with composer and arranger, so two editions of a piece can be told apart. */
const NoteLabel = ({ note }: { note: NoteItem }) => {
    const { t } = useTranslation();
    const people = [note.author?.name, note.arranger?.name && t("scores.arrangedBy", { name: note.arranger.name })]
        .filter(Boolean)
        .join(", ");
    return (
        <>
            <Link to={`/noteManagement/notes/${note.id}`} className="tree-name block hover:underline" draggable={false}>
                {note.name}
            </Link>
            {people && <span className="tree-people">{people}</span>}
        </>
    );
};

const FolderContent = ({ folder, ...tree }: { folder: LoadableFolder } & Omit<TreeNodeProps, "element">) => {
    const { t } = useTranslation();
    const { onLoad, failedIds, depth } = tree;
    const children = folder.elements;
    const failed = failedIds.has(folder.id);
    // Runs again after a refetch of the root folders, which drops the loaded content.
    useEffect(() => {
        if (!children && !failed) onLoad(folder);
    }, [children, failed, folder, onLoad]);

    if (!children) {
        return (
            <p className="tree-hint" role="status">
                {failed ? t("folderPage.loadFailed") : t("loading")}{" "}
                {failed && (
                    <button type="button" className="cursor-pointer font-semibold underline" onClick={() => onLoad(folder)}>
                        {t("folderPage.retry")}
                    </button>
                )}
            </p>
        );
    }
    if (children.length === 0) return <p className="tree-hint">{t("folderPage.empty")}</p>;
    return (
        <div className="d-tree-content">
            <ul className="d-tree-container">
                {children.map((child) => (
                    <TreeNode key={child.id} element={child} {...tree} depth={depth + 1} />
                ))}
            </ul>
        </div>
    );
};

type ActionProps = React.ComponentProps<"button"> & { label: string; icon: ReactNode };

/** Props are passed on, so it also works as the trigger of a dialog. */
const Action = ({ label, icon, ...props }: ActionProps) => (
    <button type="button" className="tree-action" aria-label={label} title={label} {...props}>
        {icon}
    </button>
);

const EditAction = ({ element }: { element: ElementItem }) => {
    const { t } = useTranslation();
    const queryClient = useQueryClient();
    return (
        <UpdateFolderOrNote
            element={element}
            onDelete={(id) =>
                queryClient.setQueryData(parentDecksQueryKey, (nodes: ElementItem[] = []) => deleteChild(id, nodes))
            }
            trigger={<Action label={t("folderPage.edit", { name: element.name })} icon={<Pencil />} />}
        />
    );
};

const FolderActions = ({ folder }: { folder: FolderItem }) => {
    const { t } = useTranslation();
    const navigate = useNavigate();
    // "I am holding this Mappe, sweep it": the inventory starts right at the folder.
    const target = `/inventory?folderId=${folder.id}&folderName=${encodeURIComponent(folder.name ?? "")}`;
    return <Action label={t("inventory.start")} icon={<ClipboardCheck />} onClick={() => navigate(target)} />;
};

const NoteActions = ({ note }: { note: NoteItem }) => {
    const { t } = useTranslation();
    const dispatch = useAppDispatch();
    const isOnline = useOnlineStatus();
    const [copied, setCopied] = useState(false);

    const copyLink = async () => {
        await navigator.clipboard.writeText(`${window.location.origin}/ui/noteManagement/notes/${note.id}`);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 2000);
    };

    return (
        <>
            <Action
                label={t("upload-pdf")}
                icon={<Upload />}
                onClick={() => {
                    dispatch(setSelectedFolder(note));
                    dispatch(setNotePDFUploadOpen(true));
                }}
            />
            {note.pdfAvailable && isOnline && <Action label={t("show-pdf")} icon={<Eye />} onClick={() => void openPdf(note.id)} />}
            <Action label={t(copied ? "folderPage.linkCopied" : "folderPage.copyLink")} icon={<Copy />} onClick={copyLink} />
        </>
    );
};

const openPdf = async (noteId: string) => {
    // Opened before the request: afterwards the browser would block the new tab.
    const win = window.open();
    if (!win) return;
    try {
        const { data } = await axios.get<string>(`${apiURL}/v1/elements/${noteId}/pdf`);
        const frame = win.document.createElement("iframe");
        frame.src = data;
        frame.style.cssText = "border:0;position:fixed;inset:0;width:100%;height:100%";
        win.document.body.append(frame);
    } catch (error) {
        console.error(error);
        win.close();
    }
};
