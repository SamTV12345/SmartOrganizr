import { useQuery } from "@tanstack/react-query"
import { ArrowLeft, FileText, Loader2 } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Link, useParams } from "react-router-dom"
import { buttonVariants } from "@/components/ui/button"
import { cn } from "@/src/lib/utils"
import { $api, http as axios } from "@/src/api/client"
import { NoteScoreCard } from "@/src/components/notes/NoteScoreCard"
import { useOnlineStatus } from "@/src/offline/useOnlineStatus"
import { apiURL } from "@/src/Keycloak"
import { pdfKey, playPath } from "@/src/player/notePdf"

const MANAGERS = ["LEITER", "CO_LEITER"]

/** The notes of one part of the club: read once by a manager, transposed by everybody for their instrument. */
export const PartNotesView = () => {
    const { t } = useTranslation()
    const isOnline = useOnlineStatus()
    const { clubId = "", scoreId = "", partId = "" } = useParams()
    const { data: score, isLoading, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/scores/{scoreId}", { params: { path: { clubId, scoreId } } })
    const { data: permissions } = useQuery({
        queryKey: ["club-permissions", clubId],
        queryFn: () => axios.get<{ role: string }>(`${apiURL}/v1/clubs/${clubId}/me/permissions`),
    })
    const part = score?.parts?.find((p) => p.id === partId)
    const sheetKey = pdfKey({ kind: "part", clubId, scoreId, partId })

    if (isLoading) {
        return (
            <div className="flex h-full items-center justify-center">
                <Loader2 className="text-muted-foreground size-6 animate-spin" />
            </div>
        )
    }
    return (
        <main className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <PartTitle name={part?.name} score={score} />
                <div className="flex flex-wrap gap-3">
                    <Link to={`/clubs/${clubId}?section=notenarchiv`} className={cn(buttonVariants({ variant: "outline" }))}>
                        <ArrowLeft className="mr-2 size-4" />
                        {t("partNotes.back")}
                    </Link>
                    {part && !part.hasNotes && (
                        <Link to={playPath(sheetKey)} className={cn(buttonVariants({ variant: "outline" }))}>
                            <FileText className="mr-2 size-4" />
                            {t("partNotes.original")}
                        </Link>
                    )}
                </div>
            </div>
            {isError && <p role="alert" className="text-destructive text-sm">{t("noteScore.loadFailed")}</p>}
            {part && isOnline && permissions && (
                <NoteScoreCard key={sheetKey} sheetKey={sheetKey} title={`${score?.title} – ${part.name}`} partName={part.name} hasPdf mayEdit={MANAGERS.includes(permissions.data.role)} />
            )}
        </main>
    )
}

type Score = { title: string; composer?: string; arranger?: string }

const PartTitle = ({ name, score }: { name?: string; score?: Score }) => {
    const { t } = useTranslation()
    const arranger = score?.arranger && t("scores.arrangedBy", { name: score.arranger })
    return (
        <div className="min-w-0">
            <h1 className="text-3xl font-bold wrap-anywhere md:text-4xl">{name ?? t("partNotes.notFound")}</h1>
            <p className="text-muted-foreground mt-1">{[score?.title, score?.composer, arranger].filter(Boolean).join(" · ")}</p>
        </div>
    )
}
