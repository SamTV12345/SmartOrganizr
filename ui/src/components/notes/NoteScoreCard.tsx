import { ChangeEvent, useMemo, useRef, useState } from "react"
import { useNavigate } from "react-router-dom"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { FileText, ArrowDownUp, ImageUp, Loader2, Music, Play, Trash2 } from "lucide-react"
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
import { TranspositionControls } from "@/src/score/TranspositionControls"
import { NO_TRANSPOSITION, transposeMusicXml } from "@/src/score/transpose"
import { useScoreTransposition } from "@/src/score/useScoreTransposition"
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

/** What went wrong, as a key of the translations. */
const problemOf = (score: NoteScore, startError: Error | null) => {
  if (startError) return startError instanceof TooManyPagesError ? "noteScore.tooMany" : "noteScore.startFailed"
  if (score.status !== "FAILED") return undefined
  if (score.error === "NO_STAVES") return "noteScore.noStaves"
  return score.error === "TIMEOUT" ? "noteScore.timeout" : "noteScore.failed"
}

/** Reads the notes of a piece from photos or its PDF and shows them freshly drawn. */
export const NoteScoreCard = ({ noteId, hasPdf }: { noteId: string; hasPdf: boolean }) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const url = `${apiURL}/v1/elements/notes/${noteId}/score`
  const queryKey = ["note-score", noteId]

  const { data: score, isError } = useQuery({
    queryKey,
    queryFn: async () => (await axios.get<NoteScore>(url)).data,
    refetchInterval: (query) => (query.state.data?.status === "RUNNING" ? 3000 : false),
  })
  const reload = async () => {
    void queryClient.invalidateQueries({ queryKey: ["note-score-xml", noteId] })
    await queryClient.invalidateQueries({ queryKey })
  }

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

  if (isError) return <p role="alert" className="text-destructive text-sm">{t("noteScore.loadFailed")}</p>
  // Without the networks there is nothing to offer, but notes read earlier stay visible.
  if (!score || (!score.available && !score.musicXml)) return null

  const running = start.isPending || score.status === "RUNNING"
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Music className="text-primary size-5" />
          {t("noteScore.title")}
        </CardTitle>
        {!score.musicXml && <CardDescription>{t("noteScore.hint")}</CardDescription>}
      </CardHeader>
      <CardContent className="space-y-4">
        {score.musicXml && <Notes noteId={noteId} musicXml={score.musicXml} />}
        {running ? <Progress uploading={start.isPending} /> : <Problem text={problemOf(score, start.error)} />}
        {score.available && (
          <Actions
            hasPdf={hasPdf}
            hasNotes={!!score.musicXml}
            disabled={running}
            onRead={start.mutate}
            onRemove={() => remove.mutate()}
          />
        )}
      </CardContent>
    </Card>
  )
}

/** The notes themselves, transposed if wanted. */
const Notes = ({ noteId, musicXml }: { noteId: string; musicXml: string }) => {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [transposition, setTransposition] = useScoreTransposition(noteId)
  const isTransposed = transposition.from !== transposition.to || transposition.octave !== NO_TRANSPOSITION.octave
  const [open, setOpen] = useState(isTransposed)
  const shown = useMemo(() => transposeMusicXml(musicXml, transposition), [musicXml, transposition])
  return (
    <>
      <p className="text-muted-foreground text-sm">{t(isTransposed ? "scoreView.transposed" : "noteScore.check")}</p>
      <div className="flex flex-wrap gap-3">
        <Button onClick={() => navigate(`/play/note/${noteId}`)}>
          <Play className="mr-2 size-4" />
          {t("player.play")}
        </Button>
        <Button variant="outline" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
          <ArrowDownUp className="mr-2 size-4" />
          {t("scoreView.transpose")}
        </Button>
      </div>
      {open && (
        <div className="max-w-sm rounded-lg border p-4">
          <TranspositionControls value={transposition} onChange={setTransposition} />
        </div>
      )}
      <MusicXmlView musicXml={shown} label={t("noteScore.title")} />
    </>
  )
}

const Progress = ({ uploading }: { uploading: boolean }) => {
  const { t } = useTranslation()
  return (
    <p role="status" className="text-muted-foreground flex items-center gap-2 text-sm">
      <Loader2 className="size-4 shrink-0 animate-spin" />
      {/* Only what has arrived at the server goes on when the page is left. */}
      {uploading ? t("noteScore.uploading") : t("noteScore.running")}
    </p>
  )
}

const Problem = ({ text }: { text?: string }) => {
  const { t } = useTranslation()
  return text ? <p role="alert" className="text-destructive text-sm">{t(text)}</p> : null
}

type ActionsProps = {
  hasPdf: boolean
  hasNotes: boolean
  disabled: boolean
  onRead: (files: Blob[]) => void
  onRemove: () => void
}

const Actions = ({ hasPdf, hasNotes, disabled, onRead, onRemove }: ActionsProps) => {
  const { t } = useTranslation()
  const input = useRef<HTMLInputElement>(null)

  const onPhotos = (e: ChangeEvent<HTMLInputElement>) => {
    const photos = Array.from(e.target.files ?? []).sort(byName)
    e.target.value = "" // so the same photo can be chosen again
    if (photos.length > 0) onRead(photos)
  }

  return (
    <>
      <div className="flex flex-wrap gap-3">
        <Button variant={hasNotes ? "outline" : "default"} disabled={disabled} onClick={() => input.current?.click()}>
          <ImageUp className="mr-2 size-4" />
          {t("noteScore.fromPhotos")}
        </Button>
        {hasPdf && (
          <Button variant="outline" disabled={disabled} onClick={() => onRead([])}>
            <FileText className="mr-2 size-4" />
            {t("noteScore.fromPdf")}
          </Button>
        )}
        {hasNotes && (
          <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" disabled={disabled} />}>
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
                <AlertDialogAction onClick={onRemove}>{t("noteScore.remove")}</AlertDialogAction>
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
  )
}
