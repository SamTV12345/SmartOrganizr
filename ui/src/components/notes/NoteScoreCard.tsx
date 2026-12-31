import { ChangeEvent, useRef, useState } from "react"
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
import { usePagesChanged } from "@/src/api/notePages"
import { ReadNotes } from "@/src/components/notes/ReadNotes"
import { isCorrected } from "@/src/score/edit"
import { fetchPdfBlob, notesUrl } from "@/src/player/notePdf"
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

/** The notes of a sheet with what can be done to them. */
const useNoteScore = (sheetKey: string) => {
  const queryClient = useQueryClient()
  const pagesChanged = usePagesChanged()
  const url = notesUrl(sheetKey)
  const queryKey = ["note-score", sheetKey]

  const { data: score, isError } = useQuery({
    queryKey,
    queryFn: async () => (await axios.get<NoteScore>(url)).data,
    refetchInterval: (query) => (query.state.data?.status === "RUNNING" ? 3000 : false),
  })
  const reload = async () => {
    void queryClient.invalidateQueries({ queryKey: ["note-score-xml", sheetKey] })
    await queryClient.invalidateQueries({ queryKey })
  }

  const start = useMutation({
    // Without files the PDF of the sheet is read.
    mutationFn: async (files: Blob[]) => {
      const form = new FormData()
      for (const page of await toPages(files.length > 0 ? files : [await fetchPdfBlob(sheetKey)])) {
        form.append("files", page, "page.jpg")
      }
      return axios.post(url, form)
    },
    // The server keeps photos of a piece without pages as its pages.
    onSuccess: () => pagesChanged(sheetKey),
    onSettled: reload,
  })
  const remove = useMutation({ mutationFn: () => axios.delete(url), onSettled: reload })
  return { score, isError, start, remove, running: start.isPending || score?.status === "RUNNING" }
}

type Props = {
  /** The piece or the club's part (see notePdf.ts). */
  sheetKey: string
  title: string
  /** Name of the part; it tells which instrument the notes are written for. */
  partName?: string
  hasPdf: boolean
  /** Whether the user may read, correct and remove the notes. */
  mayEdit: boolean
}

/** Reads the notes of a sheet from photos or its PDF and shows them freshly drawn. */
export const NoteScoreCard = ({ sheetKey, title, partName, hasPdf, mayEdit }: Props) => {
  const { t } = useTranslation()
  const { score, isError, start, remove, running } = useNoteScore(sheetKey)

  if (isError) return <p role="alert" className="text-destructive text-sm">{t("noteScore.loadFailed")}</p>
  // Without the networks there is nothing to offer, but notes read earlier stay visible.
  if (!score || (!score.available && !score.musicXml)) return null
  if (!mayEdit && !score.musicXml && !running) return <p className="text-muted-foreground text-sm">{t("partNotes.none")}</p>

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
        {score.musicXml && <ReadNotes sheetKey={sheetKey} title={title} partName={partName} musicXml={score.musicXml} locked={running} mayEdit={mayEdit} />}
        {running ? <Progress uploading={start.isPending} /> : <Problem text={problemOf(score, start.error)} />}
        {score.available && mayEdit && (
          <Actions
            hasPdf={hasPdf}
            hasNotes={!!score.musicXml}
            corrected={!!score.musicXml && isCorrected(score.musicXml)}
            disabled={running}
            onRead={start.mutate}
            onRemove={() => remove.mutate()}
          />
        )}
      </CardContent>
    </Card>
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
  corrected: boolean
  disabled: boolean
  onRead: (files: Blob[]) => void
  onRemove: () => void
}

const Actions = ({ hasPdf, hasNotes, corrected, disabled, onRead, onRemove }: ActionsProps) => {
  const { t } = useTranslation()
  const input = useRef<HTMLInputElement>(null)
  /** Files to read once the user agrees to lose the corrections. */
  const [waiting, setWaiting] = useState<Blob[]>()
  const read = (files: Blob[]) => (corrected ? setWaiting(files) : onRead(files))

  const onPhotos = (e: ChangeEvent<HTMLInputElement>) => {
    const photos = Array.from(e.target.files ?? []).sort(byName)
    e.target.value = "" // so the same photo can be chosen again
    if (photos.length > 0) read(photos)
  }

  return (
    <>
      <div className="flex flex-wrap gap-3">
        <Button variant={hasNotes ? "outline" : "default"} disabled={disabled} onClick={() => input.current?.click()}>
          <ImageUp className="mr-2 size-4" />
          {t("noteScore.fromPhotos")}
        </Button>
        {hasPdf && (
          <Button variant="outline" disabled={disabled} onClick={() => read([])}>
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
      <AlertDialog open={waiting !== undefined} onOpenChange={(open) => !open && setWaiting(undefined)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("scoreEdit.overwrite")}</AlertDialogTitle>
            <AlertDialogDescription>{t("scoreEdit.overwriteHint")}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (waiting) onRead(waiting)
                setWaiting(undefined)
              }}
            >
              {t("scoreEdit.overwriteConfirm")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
      <p className="text-muted-foreground text-xs">
        {t("noteScore.photosHint")} {!hasPdf && t("noteScore.photosKept")}
      </p>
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
