import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { $api } from "@/src/api/client";
import { apiURL } from "@/src/Keycloak";
import { ArrowLeft, ChevronLeft, ChevronRight, Download, Eye, FileMusic, FilePlus, FileText, Hash, LayoutGrid, Loader2, Play } from "lucide-react";
import { useTranslation } from "react-i18next";

import { NoteDetail } from "@/src/models/NoteDetail";

import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { useOnlineStatus } from "@/src/offline/useOnlineStatus";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { http as axios } from "@/src/api/client";
import type { InventoryLookup } from "@/src/api/types";
import { useDateFormat } from "@/src/hooks/useDateFormat";
import { fetchNotePdfBlob } from "@/src/player/notePdf";
import { DeleteElementButton } from "@/src/components/DeleteElementButton";
import { AddPagesDialog } from "@/src/components/notes/AddPagesDialog";
import { PageOrder } from "@/src/components/notes/PageOrder";
import { NoteScoreCard } from "@/src/components/notes/NoteScoreCard";
import { getOfflinePdf } from "@/src/offline/offlineSheetMusic";

export const NoteDetailView = () => {
    const { id } = useParams();
    const queryClient = useQueryClient();
    const { data: lastSeen } = useQuery<InventoryLookup>({
        queryKey: ["inventory-last-seen", id],
        queryFn: async () =>
            (await axios.get<InventoryLookup>(`${apiURL}/v1/inventory/notes/${id}/last-seen`)).data,
        enabled: !!id,
    });
    // The number is what gets stamped on every loose sheet of the piece, so it
    // belongs on the note itself — not only inside a running sweep.
    const assignNumber = useMutation({
        mutationFn: async () => axios.post(`${apiURL}/v1/inventory/notes/${id}/number`, {}),
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ["inventory-last-seen", id] }),
    });
    const navigate = useNavigate();
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const isOnline = useOnlineStatus();

    const { data: rawData, isLoading } = $api.useQuery(
        "get",
        "/v1/elements/notes/{noteId}",
        { params: { path: { noteId: id ?? "" } } },
        { enabled: !!id }
    );

    const data = rawData as NoteDetail | undefined;
    const currentNote = data?.currentNote;
    const previousNote = data?.previousNote;
    const nextNote = data?.nextNote;

    const [pdfUrl, setPdfUrl] = useState<string>();
    // A PDF saved for the play mode can still be shown and played without network.
    const [hasOfflineCopy, setHasOfflineCopy] = useState(false);
    useEffect(() => {
        let cancelled = false;
        setHasOfflineCopy(false);
        if (id) {
            getOfflinePdf(id).then((pdf) => !cancelled && setHasOfflineCopy(!!pdf), () => undefined);
        }
        return () => {
            cancelled = true;
        };
    }, [id]);
    const [showPdf, setShowPdf] = useState(false);
    const [arranging, setArranging] = useState(false);
    const canOpenPdf = !!currentNote?.pdfAvailable && (isOnline || hasOfflineCopy);
    const [pdfLoading, setPdfLoading] = useState(false);
    const [pdfError, setPdfError] = useState(false);

    // Reset the viewer for another note or other pages; release the object URL.
    const resetViewer = useCallback(() => {
        setShowPdf(false);
        setArranging(false);
        setPdfError(false);
        setPdfUrl((old) => {
            if (old) URL.revokeObjectURL(old);
            return undefined;
        });
    }, []);
    useEffect(resetViewer, [id, resetViewer]);

    const loadPdf = async (): Promise<string | undefined> => {
        if (pdfUrl) return pdfUrl;
        if (!id) return undefined;
        setPdfLoading(true);
        setPdfError(false);
        try {
            const url = URL.createObjectURL(await fetchNotePdfBlob(id));
            setPdfUrl(url);
            return url;
        } catch {
            setPdfError(true);
            return undefined;
        } finally {
            setPdfLoading(false);
        }
    };

    const onTogglePdf = async () => {
        if (showPdf) {
            setShowPdf(false);
            return;
        }
        const url = await loadPdf();
        if (url) setShowPdf(true);
    };

    const onDownloadPdf = async () => {
        const url = await loadPdf();
        if (!url) return;
        const link = document.createElement("a");
        link.href = url;
        link.download = `${currentNote?.name ?? "note"}.pdf`;
        link.click();
    };

    const metaItems = useMemo(
        () => [
            { label: t("title"), value: currentNote?.name || "-" },
            { label: t("author"), value: currentNote?.author?.name || "-" },
            { label: t("arranger"), value: currentNote?.arranger?.name || "-" },
            { label: t("description"), value: currentNote?.description || "-" },
            { label: t("numberOfPages"), value: String(currentNote?.numberOfPages ?? "-") },
            { label: t("superFolder"), value: currentNote?.parent?.name || "-" },
            { label: t("noteDetail.indexInFolder"), value: data?.index === undefined ? "-" : String(data.index + 1) },
        ],
        [currentNote, data?.index, t]
    );

    if (isLoading) {
        return (
            <div className="flex h-full items-center justify-center">
                <Loader2 className="size-6 animate-spin text-muted-foreground" />
            </div>
        );
    }

    if (!currentNote) {
        return (
            <main className="mx-auto w-full max-w-4xl px-4 py-6 md:px-6 md:py-8">
                <Card>
                    <CardHeader>
                        <CardTitle>{t("noteDetail.notFound")}</CardTitle>
                        <CardDescription>{t("noteDetail.notFoundHint")}</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <Button onClick={() => navigate("/noteManagement/notes")}>
                            <ArrowLeft className="mr-2 size-4" />
                            {t("noteDetail.backToSearch")}
                        </Button>
                    </CardContent>
                </Card>
            </main>
        );
    }

    return (
        <main className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <section>
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <h1 className="text-3xl font-bold md:text-4xl">{currentNote.name}</h1>
                        <p className="text-muted-foreground mt-1">
                            {[currentNote.author?.name, currentNote.arranger?.name && t("scores.arrangedBy", { name: currentNote.arranger.name }), currentNote.parent?.name].filter(Boolean).join(" · ")}
                        </p>
                        {lastSeen?.lastSeenAt && (
                            <p className="text-muted-foreground mt-1 text-sm">
                                {t("inventory.lastSeen", {
                                    folder: lastSeen.lastSeenFolder,
                                    date: formatDateOnly(lastSeen.lastSeenAt),
                                })}
                            </p>
                        )}
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        <Button variant="outline" onClick={() => navigate("/noteManagement/notes")}>
                            <ArrowLeft className="mr-2 size-4" />
                            {t("noteDetail.backToSearch")}
                        </Button>
                        {isOnline && (
                            <DeleteElementButton
                                element={{ id: currentNote.id, name: currentNote.name, type: "note" }}
                                onDeleted={() => navigate("/noteManagement/notes", { replace: true })}
                            />
                        )}
                    </div>
                </div>
            </section>

            <div className="grid gap-4 lg:grid-cols-[2fr_1fr]">
                <Card>
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2">
                            <FileMusic className="size-5 text-primary" />
                            {t("noteDetail.detailsTitle")}
                        </CardTitle>
                        <CardDescription>{t("noteDetail.detailsHint")}</CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-4">
                        {metaItems.map((item) => (
                            <div key={item.label} className="grid gap-1">
                                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{item.label}</p>
                                <p className="text-sm">{item.value}</p>
                            </div>
                        ))}
                        <div className="grid gap-1">
                            <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                                {t("inventory.numberLabel")}
                            </p>
                            {lastSeen?.inventoryNo ? (
                                <p className="text-sm font-semibold">
                                    {t("inventory.number", { no: lastSeen.inventoryNo })}
                                </p>
                            ) : (
                                <Button
                                    variant="outline"
                                    size="sm"
                                    className="w-fit"
                                    disabled={assignNumber.isPending}
                                    onClick={() => assignNumber.mutate()}
                                >
                                    <Hash className="mr-2 size-4" />
                                    {t("inventory.assignNumber")}
                                </Button>
                            )}
                        </div>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>{t("noteDetail.navigation")}</CardTitle>
                        <CardDescription>{t("noteDetail.navigationHint")}</CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-3">
                        <Button
                            variant="outline"
                            className="w-full justify-between"
                            disabled={!previousNote}
                            onClick={() => previousNote && navigate(`/noteManagement/notes/${previousNote.id}`)}
                        >
                            <span className="truncate">{previousNote?.name || t("noteDetail.noPrevious")}</span>
                            <ChevronLeft className="size-4" />
                        </Button>
                        <Separator />
                        <Button
                            variant="outline"
                            className="w-full justify-between"
                            disabled={!nextNote}
                            onClick={() => nextNote && navigate(`/noteManagement/notes/${nextNote.id}`)}
                        >
                            <span className="truncate">{nextNote?.name || t("noteDetail.noNext")}</span>
                            <ChevronRight className="size-4" />
                        </Button>
                    </CardContent>
                </Card>
            </div>

            {isOnline && <NoteScoreCard key={currentNote.id} sheetKey={currentNote.id} title={currentNote.name ?? ""} hasPdf={!!currentNote.pdfAvailable} mayEdit />}

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <FileText className="size-5 text-primary" />
                        {currentNote.pdfAvailable ? "PDF" : t("sheetPages.title")}
                    </CardTitle>
                    {!currentNote.pdfAvailable && <CardDescription>{t("sheetPages.none")}</CardDescription>}
                </CardHeader>
                <CardContent className="space-y-4">
                    {currentNote.pdfAvailable && !canOpenPdf && <p className="text-muted-foreground text-sm">{t("offline.pdfPlaceholder")}</p>}
                    {!arranging && (
                        <div className="flex flex-wrap gap-3">
                            {canOpenPdf && (
                                <>
                                    <Button onClick={() => navigate(`/play/note/${currentNote.id}`)}>
                                        <Play className="mr-2 size-4" />
                                        {t("player.play")}
                                    </Button>
                                    <Button variant="outline" onClick={onTogglePdf} disabled={pdfLoading}>
                                        {pdfLoading ? (
                                            <Loader2 className="mr-2 size-4 animate-spin" />
                                        ) : (
                                            <Eye className="mr-2 size-4" />
                                        )}
                                        {showPdf ? t("hide-pdf") : t("show-pdf")}
                                    </Button>
                                    <Button variant="outline" onClick={onDownloadPdf} disabled={pdfLoading}>
                                        <Download className="mr-2 size-4" />
                                        {t("download-pdf")}
                                    </Button>
                                </>
                            )}
                            {isOnline && (
                                <AddPagesDialog
                                    note={currentNote}
                                    onChanged={resetViewer}
                                    trigger={
                                        <Button variant={currentNote.pdfAvailable ? "outline" : "default"}>
                                            <FilePlus className="mr-2 size-4" />
                                            {t("sheetPages.add")}
                                        </Button>
                                    }
                                />
                            )}
                            {isOnline && canOpenPdf && (
                                <Button variant="outline" onClick={() => setArranging(true)}>
                                    <LayoutGrid className="mr-2 size-4" />
                                    {t("sheetPages.arrange")}
                                </Button>
                            )}
                        </div>
                    )}
                    {arranging && <PageOrder noteId={currentNote.id} onDone={resetViewer} />}
                    {pdfError && <p className="text-sm text-destructive">{t("pdf-load-failed")}</p>}
                    {!arranging && showPdf && pdfUrl && <iframe src={pdfUrl} title={currentNote.name} className="h-[75vh] w-full rounded-lg border" />}
                </CardContent>
            </Card>
        </main>
    );
};

