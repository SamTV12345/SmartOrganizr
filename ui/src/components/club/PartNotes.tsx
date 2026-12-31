import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Loader2, Music } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Link } from "react-router-dom"
import { Button, buttonVariants } from "@/components/ui/button"
import { cn } from "@/src/lib/utils"
import { http as axios } from "@/src/api/client"
import type { components } from "@/src/api/schema"
import { fetchPdfBlob, notesUrl, pdfKey } from "@/src/player/notePdf"
import { toPages } from "@/src/utils/sheetPages"

export type Part = components["schemas"]["dto.ClubScorePartDto"]
type Score = { clubId: string; scoreId: string }

export const isReading = (part: Part) => part.notesStatus === "RUNNING"

/** Leads to the notes of a part; before they are read only managers can do something there. */
export const PartNotesLink = ({ clubId, scoreId, part, canRead }: Score & { part: Part; canRead: boolean }) => {
    const { t } = useTranslation()
    if (!part.hasNotes && !canRead && !isReading(part)) return null
    const failed = part.notesStatus === "FAILED"
    const label = t(isReading(part) ? "partNotes.reading" : part.hasNotes ? "partNotes.show" : "partNotes.read")
    return (
        <Link
            to={`/clubs/${clubId}/scores/${scoreId}/parts/${part.id}`}
            aria-label={`${label}: ${part.name}`}
            className={cn(buttonVariants({ variant: part.hasNotes ? "secondary" : "ghost", size: "sm" }))}
        >
            {isReading(part) ? <Loader2 className="size-4 animate-spin" /> : <Music className="size-4" />}
            {label}
            {failed && !part.hasNotes && <span className="text-destructive">({t("scores.uploadFailed")})</span>}
        </Link>
    )
}

/** Sends every part that has no notes yet to the server, which reads one after the other. */
export const ReadAllParts = ({ clubId, scoreId, parts, onSent }: Score & { parts: Part[]; onSent: () => void }) => {
    const { t } = useTranslation()
    const queryClient = useQueryClient()
    const [sent, setSent] = useState(0)
    const [failed, setFailed] = useState<string[]>([])
    const unread = parts.filter((part) => !part.hasNotes && !isReading(part))

    const read = useMutation({
        mutationFn: async (waiting: Part[]) => {
            setFailed([])
            for (const [i, part] of waiting.entries()) {
                setSent(i + 1)
                const key = pdfKey({ kind: "part", clubId, scoreId, partId: part.id })
                try {
                    const form = new FormData()
                    for (const page of await toPages([await fetchPdfBlob(key)])) form.append("files", page, "page.jpg")
                    await axios.post(notesUrl(key), form)
                } catch {
                    setFailed((names) => [...names, part.name])
                }
                void queryClient.invalidateQueries({ queryKey: ["note-score", key] })
                onSent()
            }
        },
    })

    if (unread.length === 0 && !read.isPending && failed.length === 0) return null
    return (
        <div className="space-y-1">
            <Button variant="outline" size="sm" disabled={read.isPending || unread.length === 0} onClick={() => read.mutate(unread)}>
                {read.isPending ? <Loader2 className="size-4 animate-spin" /> : <Music className="size-4" />}
                {t("partNotes.readAll")}
            </Button>
            <p role="status" className="text-muted-foreground text-xs">
                {read.isPending ? t("partNotes.sending", { current: sent, total: read.variables.length }) : t("partNotes.readAllHint")}
            </p>
            {failed.length > 0 && (
                <p role="alert" className="text-destructive text-xs">
                    {t("partNotes.sendFailed", { names: failed.join(", ") })}
                </p>
            )}
        </div>
    )
}
