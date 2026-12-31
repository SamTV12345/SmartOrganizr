import { useMutation } from "@tanstack/react-query"
import { ArrowLeft, ArrowRight, Loader2, Trash2 } from "lucide-react"
import type { PDFDocumentProxy } from "pdfjs-dist"
import { useEffect, useState } from "react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { orderPages, usePagesChanged } from "@/src/api/notePages"
import { openPdf } from "@/src/player/pdfjs"
import { PdfPageCanvas } from "@/src/player/PdfPageCanvas"

/** The pages of a piece as small pictures, to be moved and removed. */
export const PageOrder = ({ noteId, onDone }: { noteId: string; onDone: () => void }) => {
    const { t } = useTranslation()
    const pagesChanged = usePagesChanged()
    const [doc, setDoc] = useState<PDFDocumentProxy | null>()
    const [order, setOrder] = useState<number[]>([])

    useEffect(() => {
        let dispose = () => undefined as void
        let left = false
        openPdf(noteId).then(
            (opened) => {
                dispose = opened.dispose
                if (left) return dispose()
                setDoc(opened.doc)
                setOrder(Array.from({ length: opened.doc.numPages }, (_, i) => i + 1))
            },
            () => !left && setDoc(null),
        )
        return () => {
            left = true
            dispose()
        }
    }, [noteId])

    const save = useMutation({
        mutationFn: () => orderPages(noteId, order),
        onSuccess: async () => {
            await pagesChanged(noteId)
            onDone()
        },
    })
    const move = (index: number, by: number) => {
        const next = [...order]
        next.splice(index + by, 0, ...next.splice(index, 1))
        setOrder(next)
    }

    if (doc === undefined) return <Loader2 className="text-muted-foreground size-6 animate-spin" />
    if (doc === null) return <p role="alert" className="text-destructive text-sm">{t("pdf-load-failed")}</p>
    const changed = order.length !== doc.numPages || order.some((page, i) => page !== i + 1)
    return (
        <div className="space-y-4">
            <ol className="flex flex-wrap gap-4">
                {order.map((page, i) => (
                    <li key={page} className="space-y-1" aria-label={t("sheetPages.page", { number: page })}>
                        <div className="bg-muted flex h-44 w-32 items-center justify-center">
                            <PdfPageCanvas doc={doc} pageNumber={page} maxWidth={128} maxHeight={176} />
                        </div>
                        <div className="flex justify-between">
                            <Button variant="ghost" size="icon" disabled={i === 0} aria-label={t("sheetPages.left", { number: page })} onClick={() => move(i, -1)}>
                                <ArrowLeft className="size-4" />
                            </Button>
                            <Button variant="ghost" size="icon" aria-label={t("sheetPages.delete", { number: page })} onClick={() => setOrder(order.filter((p) => p !== page))}>
                                <Trash2 className="size-4" />
                            </Button>
                            <Button variant="ghost" size="icon" disabled={i === order.length - 1} aria-label={t("sheetPages.right", { number: page })} onClick={() => move(i, 1)}>
                                <ArrowRight className="size-4" />
                            </Button>
                        </div>
                    </li>
                ))}
            </ol>
            {save.isError && <p role="alert" className="text-destructive text-sm">{t("sheetPages.orderFailed")}</p>}
            <div className="flex flex-wrap gap-3">
                <Button disabled={!changed || save.isPending} onClick={() => save.mutate()}>{t("sheetPages.saveOrder")}</Button>
                <Button variant="ghost" onClick={onDone}>{t("cancel")}</Button>
            </div>
        </div>
    )
}
