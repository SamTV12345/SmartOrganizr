import { useMutation } from "@tanstack/react-query"
import { type ReactElement, useState } from "react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { pagesProblem, uploadPages, usePagesChanged } from "@/src/api/notePages"
import { SheetFilesPicker } from "@/src/components/notes/SheetFilesPicker"

type Props = { note: { id: string; name: string; pdfAvailable?: boolean }; trigger: ReactElement; onChanged?: () => void }

/** Adds photos and PDFs to a piece that exists already. */
export const AddPagesDialog = ({ note, trigger, onChanged }: Props) => {
    const { t } = useTranslation()
    const pagesChanged = usePagesChanged()
    const [open, setOpen] = useState(false)
    const [files, setFiles] = useState<File[]>([])
    const [replace, setReplace] = useState(false)

    const upload = useMutation({
        mutationFn: () => uploadPages(note.id, files, replace),
        onSuccess: async () => {
            await pagesChanged(note.id)
            toggle(false)
            onChanged?.()
        },
    })
    const toggle = (next: boolean) => {
        setOpen(next)
        setFiles([])
        setReplace(false)
        upload.reset()
    }

    return (
        <Dialog open={open} onOpenChange={toggle}>
            <DialogTrigger render={trigger} />
            <DialogContent className="max-h-[90dvh] overflow-y-auto">
                <DialogTitle>{t("sheetPages.add")}</DialogTitle>
                <DialogDescription className="wrap-anywhere">{note.name}</DialogDescription>
                <SheetFilesPicker files={files} onChange={setFiles} disabled={upload.isPending} />
                {note.pdfAvailable && (
                    <label className="flex items-center gap-2 text-sm">
                        <Checkbox checked={replace} onCheckedChange={(checked) => setReplace(checked === true)} disabled={upload.isPending} />
                        {t("sheetPages.replace")}
                    </label>
                )}
                {note.pdfAvailable && !replace && <p className="text-muted-foreground text-sm">{t("sheetPages.addHint")}</p>}
                {upload.isError && <p role="alert" className="text-destructive text-sm">{t(pagesProblem(upload.error))}</p>}
                <DialogFooter>
                    <Button disabled={files.length === 0 || upload.isPending} onClick={() => upload.mutate()}>
                        {t(upload.isPending ? "sheetPages.uploading" : "sheetPages.save")}
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
