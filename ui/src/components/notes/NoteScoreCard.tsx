import { ChangeEvent, useRef } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { FileText, ImageUp, Loader2, Music, Trash2 } from "lucide-react"
import { useTranslation } from "react-i18next"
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
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import { MusicXmlView } from "@/src/components/notes/MusicXmlView"
import { fetchNotePdfBlob } from "@/src/player/notePdf"
import { TooManyPagesError, toPages } from "@/src/utils/sheetPages"

type NoteScore = {
  available: boolean
  status: "" | "RUNNING" | "DONE" | "FAILED"
  error?: string
  musicXml?: string
}

const byName = (a: File, b: File) => a.name.localeCompare(b.name, undefined, { numeric: true })

/** Reads the notes of a piece from photos or its PDF and shows them freshly drawn. */
export const NoteScoreCard = ({ noteId, hasPdf }: { noteId: string; hasPdf: boolean }) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const input = useRef<HTMLInputElement>(null)
  const url = `${apiURL}/v1/elements/notes/${noteId}/score`
  const queryKey = ["note-score", noteId]

  const { data: score, isError } = useQuery({
    queryKey,
    queryFn: async () => (await axios.get<NoteScore>(url)).data,
    refetchInterval: (query) => (query.state.data?.status === "RUNNING" ? 3000 : false),
  })
  const reload = () => queryClient.invalidateQueries({ queryKey })

  const start = useMutation({
    // Without files the PDF of the piece is read.
    mutationFn: async (files: Blob[]) => {
      const form = new FormData()
      for (const page of await toPages(files.length > 0 ? files : [await fetchNotePdfBlob(noteId)])) {
        form.append("files", page, "page.jpg")
      }
      return axios.post(url, form)
    },
    onSettled: reload,
  })
  const remove = useMutation({ mutationFn: () => axios.delete(url), onSettled: reload })

  const onPhotos = (e: ChangeEvent<HTMLInputElement>) => {
    const photos = Array.from(e.target.files ?? []).sort(byName)
    e.target.value = "" // so the same photo can be chosen again
    if (photos.length > 0) start.mutate(photos)
  }

  if (isError) return <p role="alert" className="text-destructive text-sm">{t("noteScore.loadFailed")}</p>
  // Without the recognition service there is nothing to offer, but notes read earlier stay visible.
  if (!score || (!score.available && !score.musicXml)) return null

  // Only what has arrived at the server goes on when the page is left.
  const uploading = start.isPending
  const running = uploading || score.status === "RUNNING"
  const failure = () => {
    if (start.error instanceof TooManyPagesError) return t("noteScore.tooMany")
    if (start.isError) return t("noteScore.startFailed")
    if (score.status !== "FAILED") return undefined
    if (score.error === "NO_STAVES") return t("noteScore.noStaves")
    return score.error === "TIMEOUT" ? t("noteScore.timeout") : t("noteScore.failed")
  }
  const problem = running ? undefined : failure()

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Music className="text-primary size-5" />
          {t("noteScore.title")}
        </CardTitle>
        <CardDescription>{score.musicXml ? t("noteScore.check") : t("noteScore.hint")}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {score.musicXml && <MusicXmlView musicXml={score.musicXml} label={t("noteScore.title")} />}
        {running && (
          <p role="status" className="text-muted-foreground flex items-center gap-2 text-sm">
            <Loader2 className="size-4 shrink-0 animate-spin" />
            {uploading ? t("noteScore.uploading") : t("noteScore.running")}
          </p>
        )}
        {problem && <p role="alert" className="text-destructive text-sm">{problem}</p>}
        {score.available && (
          <>
            <div className="flex flex-wrap gap-3">
              <Button variant={score.musicXml ? "outline" : "default"} disabled={running} onClick={() => input.current?.click()}>
                <ImageUp className="mr-2 size-4" />
                {t("noteScore.fromPhotos")}
              </Button>
              {hasPdf && (
                <Button variant="outline" disabled={running} onClick={() => start.mutate([])}>
                  <FileText className="mr-2 size-4" />
                  {t("noteScore.fromPdf")}
                </Button>
              )}
              {score.musicXml && (
                <AlertDialog>
                  <AlertDialogTrigger render={<Button variant="ghost" disabled={running} />}>
                    <Trash2 className="mr-2 size-4" />
                    {t("noteScore.remove")}
                  </AlertDialogTrigger>
                  <AlertDialogContent>
                    <AlertDialogHeader>
                      <AlertDialogTitle>{t("noteScore.removeConfirm")}</AlertDialogTitle>
                      <AlertDialogDescription>{t("noteScore.removeHint")}</AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                      <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                      <AlertDialogAction onClick={() => remove.mutate()}>{t("noteScore.remove")}</AlertDialogAction>
                    </AlertDialogFooter>
                  </AlertDialogContent>
                </AlertDialog>
              )}
            </div>
            <p className="text-muted-foreground text-xs">{t("noteScore.photosHint")}</p>
            {/* No image/*: with explicit types iPhones convert their HEIC photos to JPEG. */}
            <input
              ref={input}
              type="file"
              multiple
              hidden
              accept="image/jpeg,image/png,application/pdf"
              aria-label={t("noteScore.fromPhotos")}
              onChange={onPhotos}
            />
          </>
        )}
      </CardContent>
    </Card>
  )
}
