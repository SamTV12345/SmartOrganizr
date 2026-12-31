import { type ChangeEvent, useEffect, useRef, useState } from "react"
import { ArrowDown, ArrowUp, Camera, FileText, Files, Trash2 } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"

/** With explicit types iPhones convert their HEIC photos to JPEG. */
const TYPES = ["application/pdf", "image/jpeg", "image/png"]
const byName = (a: File, b: File) => a.name.localeCompare(b.name, undefined, { numeric: true })

type Props = { files: File[]; onChange: (files: File[]) => void; disabled?: boolean }

/** Photos and PDFs for a piece, in the order in which they become its pages. */
export const SheetFilesPicker = ({ files, onChange, disabled }: Props) => {
    const { t } = useTranslation()
    const camera = useRef<HTMLInputElement>(null)
    const chooser = useRef<HTMLInputElement>(null)
    const [refused, setRefused] = useState<string[]>([])

    const onPick = (e: ChangeEvent<HTMLInputElement>) => {
        const picked = Array.from(e.target.files ?? []).sort(byName)
        e.target.value = "" // so the same file can be chosen again
        const usable = picked.filter((file) => TYPES.includes(file.type))
        setRefused(picked.filter((file) => !usable.includes(file)).map((file) => file.name))
        if (usable.length > 0) onChange([...files, ...usable])
    }
    const move = (index: number, by: number) => {
        const next = [...files]
        next.splice(index + by, 0, ...next.splice(index, 1))
        onChange(next)
    }

    return (
        <div className="space-y-3">
            {files.length > 0 && (
                <ol aria-label={t("sheetPages.list")} className="space-y-2">
                    {files.map((file, i) => (
                        <li key={`${file.name}-${file.lastModified}-${i}`} className="flex items-center gap-2 rounded-lg border p-2">
                            <Preview file={file} />
                            <span className="min-w-0 flex-1 truncate text-sm">{file.name}</span>
                            <Button type="button" variant="ghost" size="icon" disabled={disabled || i === 0} aria-label={t("sheetPages.up", { name: file.name })} onClick={() => move(i, -1)}>
                                <ArrowUp className="size-4" />
                            </Button>
                            <Button type="button" variant="ghost" size="icon" disabled={disabled || i === files.length - 1} aria-label={t("sheetPages.down", { name: file.name })} onClick={() => move(i, 1)}>
                                <ArrowDown className="size-4" />
                            </Button>
                            <Button type="button" variant="ghost" size="icon" disabled={disabled} aria-label={t("sheetPages.remove", { name: file.name })} onClick={() => onChange(files.filter((_, j) => j !== i))}>
                                <Trash2 className="size-4" />
                            </Button>
                        </li>
                    ))}
                </ol>
            )}
            <div className="grid gap-2 sm:grid-cols-2">
                <Button type="button" variant="outline" disabled={disabled} onClick={() => camera.current?.click()}>
                    <Camera className="mr-2 size-4" />
                    {t(files.length > 0 ? "sheetPages.photoMore" : "sheetPages.photo")}
                </Button>
                <Button type="button" variant="outline" disabled={disabled} onClick={() => chooser.current?.click()}>
                    <Files className="mr-2 size-4" />
                    {t("sheetPages.files")}
                </Button>
            </div>
            {refused.length > 0 && <p role="alert" className="text-destructive text-sm">{t("sheetPages.wrongType", { names: refused.join(", ") })}</p>}
            <input ref={camera} type="file" hidden accept="image/jpeg,image/png" capture="environment" aria-label={t("sheetPages.photo")} onChange={onPick} />
            <input ref={chooser} type="file" hidden multiple accept={TYPES.join(",")} aria-label={t("sheetPages.files")} onChange={onPick} />
        </div>
    )
}

const Preview = ({ file }: { file: File }) => {
    const [url, setUrl] = useState<string>()
    useEffect(() => {
        if (file.type === "application/pdf") return
        const created = URL.createObjectURL(file)
        setUrl(created)
        return () => URL.revokeObjectURL(created)
    }, [file])
    return (
        <span className="bg-muted flex h-14 w-11 shrink-0 items-center justify-center overflow-hidden rounded">
            {url ? <img src={url} alt="" className="h-full w-full object-cover" /> : <FileText className="text-muted-foreground size-5" />}
        </span>
    )
}
