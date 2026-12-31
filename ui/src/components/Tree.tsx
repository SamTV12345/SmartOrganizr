import React, { FC, useEffect, useMemo, useState } from "react";
import "./Tree.css";
import { ElementItem, isNote } from "../models/ElementItem";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import { setLoadedFolders } from "../store/CommonSlice";
import { useAppDispatch, useAppSelector } from "../store/hooks";
import { apiURL } from "../Keycloak";
import { setNotePDFUploadOpen, setSelectedFolder } from "../ModalSlice";
import {
    addChild,
    deleteChild,
    handleNewElements,
    traverseTree,
} from "../utils/ElementUtils";
import { UpdateFolderOrNote } from "@/src/components/UpdateFolderOrNote";
import { FolderItem } from "@/src/models/Folder";
import { useQueryClient } from "@tanstack/react-query";
import { useOnlineStatus } from "@/src/offline/useOnlineStatus";
import { useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";

export type TreeData = ElementItem;

type TreeNodeProps = {
    element: ElementItem;
    depth: number;
    expandedIds: Set<string>;
    onToggleFolder: (folder: FolderItem) => void;
};

interface TreeProps {
    data: TreeData[];
    /** Start with the given folders expanded and their content loaded. */
    defaultOpen?: boolean;
}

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

export const TreeElement: FC<TreeProps> = ({ data, defaultOpen = false }) => {
    const { t } = useTranslation();
    const dispatch = useAppDispatch();
    const loadedFolders = useAppSelector((state) => state.commonReducer.loadedFolders);
    const queryClient = useQueryClient();
    const [expandedIds, setExpandedIds] = useState<Set<string>>(
        () => new Set(defaultOpen ? data.map((element) => element.id) : [])
    );

    const allKnownFolderIds = useMemo(() => collectFolderIds(data), [data]);

    const loadChildren = async (event: FolderItem) => {
        if (!loadedFolders.includes(event.id)) {
            dispatch(setLoadedFolders(event.id));
            try {
                const response = await axios.get<ElementItem[]>(`${apiURL}/v1/elements/${event.id}/children`);
                const newItems = handleNewElements(event, response.data);
                const eventWithChildren = { ...event, elements: newItems };
                queryClient.setQueryData(parentDecksQueryKey, (loadedNodes: ElementItem[] = []) =>
                    traverseTree(eventWithChildren, loadedNodes)
                );
            } catch (error) {
                console.log(error);
            }
        }
    };

    const onToggleFolder = async (event: FolderItem) => {
        setExpandedIds((prev) => {
            const next = new Set(prev);
            if (next.has(event.id)) {
                next.delete(event.id);
            } else {
                next.add(event.id);
            }
            return next;
        });

        await loadChildren(event);
    };

    useEffect(() => {
        if (!defaultOpen) return;
        for (const element of data) if (element.type === "folder") void loadChildren(element);
        // Only once: the parent remounts the tree for another folder.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    return (
        <div className="tree-shell">
            <div className="tree-toolbar">
                <button
                    type="button"
                    className="tree-toolbar-button"
                    onClick={() => setExpandedIds(new Set(allKnownFolderIds))}
                >
                    {t("folderPage.expandAll")}
                </button>
                <button
                    type="button"
                    className="tree-toolbar-button"
                    onClick={() => setExpandedIds(new Set())}
                >
                    {t("folderPage.collapseAll")}
                </button>
            </div>
            <div className="tree-scroll-container">
                <ul className="d-tree-container">
                    {data?.map((tree) => (
                        <TreeNode
                            element={tree}
                            key={tree.id}
                            depth={0}
                            expandedIds={expandedIds}
                            onToggleFolder={onToggleFolder}
                        />
                    ))}
                </ul>
            </div>
        </div>
    );
};

const TreeNode: FC<TreeNodeProps> = ({
    element,
    depth,
    expandedIds,
    onToggleFolder,
}) => {
    const dispatch = useAppDispatch();
    const navigate = useNavigate();
    const { t } = useTranslation();
    const hasChild = element.type === "folder";
    const queryClient = useQueryClient();
    const isExpanded = hasChild && expandedIds.has(element.id);
    const isOnline = useOnlineStatus();


    const drag = (ev: React.DragEvent<HTMLDivElement>, id: TreeData) => {
        ev.dataTransfer.setData("id", JSON.stringify(id));
    };

    const moveToFolder = useMoveElement();

    const openPDFInNewTab = (base64URL: string) => {
        const win = window.open();
        if (win === undefined || win === null) return;
        win.document.write(
            '<iframe src="' +
                base64URL +
                '" frameborder="0" style="border:0; top:0; left:0; bottom:0; right:0; width:100%; height:100%;" allowfullscreen></iframe>'
        );
    };

    return (
        <li className="d-tree-node" key={element.id} style={{ "--depth": depth } as React.CSSProperties}>
            <div
                className={`tree-row ${hasChild ? "tree-row-folder" : ""}`}
                draggable={true}
                onDragStart={(e) => drag(e, element)}
                onDragOver={(e) => {
                    if (element.type === "folder") {
                        e.preventDefault();
                    }
                }}
                onDrop={(e) => {
                    const parsedElement = JSON.parse(e.dataTransfer.getData("id"));
                    if (parsedElement.id !== element.id) {
                        e.preventDefault();
                        moveToFolder(parsedElement, element.id);
                    }
                }}
                onClick={() => {
                    if (hasChild) {
                        onToggleFolder(element);
                    }
                }}
            >
                <button
                    type="button"
                    className={`tree-toggle ${isExpanded ? "active" : ""}`}
                    disabled={!hasChild}
                    onClick={(e) => {
                        e.stopPropagation();
                        if (hasChild) {
                            onToggleFolder(element);
                        }
                    }}
                >
                    {hasChild ? <i className="fa-solid fa-chevron-right" /> : null}
                </button>
                <div className="tree-label">
                    <i className={`fa-solid ${isNote(element) ? "fa-music" : "fa-folder"} mr-2`} />
                    <span className="tree-name">{element.name}</span>
                </div>
                <div
                    className="tree-actions"
                    onClick={(e) => {
                        e.stopPropagation();
                    }}
                >
                    <UpdateFolderOrNote
                        onDelete={(elementId) => {
                            queryClient.setQueryData(parentDecksQueryKey, (folders: ElementItem[] = []) => {
                                return deleteChild(elementId, folders);
                            });
                        }}
                        element={element}
                        trigger={<i className="fa-solid fa-pencil ml-2" />}
                    />
                    {!isNote(element) && (
                        // The inventory spec asks for this entry point on the folder
                        // itself — "I am holding this Mappe, sweep it".
                        <i
                            className="fa-solid fa-clipboard-check ml-2"
                            title={t("inventory.start")}
                            onClick={() =>
                                navigate(
                                    `/inventory?folderId=${element.id}&folderName=${encodeURIComponent(element.name ?? "")}`
                                )
                            }
                        />
                    )}
                    {isNote(element) && (
                        <i
                            className="fa-solid fa-upload ml-2"
                            onClick={() => {
                                dispatch(setSelectedFolder(element));
                                dispatch(setNotePDFUploadOpen(true));
                            }}
                        />
                    )}
                    {isNote(element) && element.pdfAvailable && isOnline && (
                        <i
                            className="fa-solid fa-eye ml-2"
                            onClick={() => {
                                axios
                                    .get<string>(apiURL + `/v1/elements/${element.id}/pdf`)
                                    .then((response) => {
                                        openPDFInNewTab(response.data);
                                    })
                                    .catch((error) => {
                                        console.log(error);
                                    });
                            }}
                        />
                    )}
                    {isNote(element) && (
                        <i
                            className="fa-solid fa-copy ml-2"
                            onClick={() => {
                                const link =
                                    window.location.protocol +
                                    "//" +
                                    window.location.host +
                                    "/ui/noteManagement/notes/" +
                                    element.id;
                                navigator.clipboard.writeText(link);
                            }}
                        />
                    )}
                </div>
            </div>

            {hasChild && isExpanded && (
                <div className="d-tree-content">
                    <ul className="d-tree-container">
                        {element.elements?.map((child) => (
                            <TreeNode
                                key={child.id}
                                element={child}
                                depth={depth + 1}
                                expandedIds={expandedIds}
                                onToggleFolder={onToggleFolder}
                            />
                        ))}
                    </ul>
                </div>
            )}
        </li>
    );
};
