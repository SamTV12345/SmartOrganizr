import { type ReactNode, useMemo, useState } from "react"
import { useNavigate } from "react-router-dom"
import { ArrowDownUp, Headphones, Pencil, Play } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { MusicXmlView } from "@/src/components/notes/MusicXmlView"
import { useSavedTempo } from "@/src/player/practice/useSavedTempo"
import { ExportButton } from "@/src/score/ExportButton"
import { PlaybackControls } from "@/src/score/PlaybackControls"
import { ScoreEditor } from "@/src/score/ScoreEditor"
import { NO_TRANSPOSITION, transposeMusicXml } from "@/src/score/transpose"
import { TranspositionControls } from "@/src/score/TranspositionControls"
import { useScoreDraft } from "@/src/score/useScoreDraft"
import { useScorePlayback } from "@/src/score/useScorePlayback"
import { useScoreTransposition } from "@/src/score/useScoreTransposition"

type Props = {
  noteId: string
  title: string
  musicXml: string
  /** While the notes are read again they cannot be corrected. */
  locked: boolean
}

/** The notes read from photos: transposed, played or corrected. */
export const ReadNotes = ({ noteId, title, musicXml: saved, locked }: Props) => {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const draft = useScoreDraft(noteId, saved)
  const { musicXml } = draft
  const [transposition, setTransposition] = useScoreTransposition(noteId)
  const isTransposed = transposition.from !== transposition.to || transposition.octave !== NO_TRANSPOSITION.octave
  const [transposeOpen, setTransposeOpen] = useState(isTransposed)
  const [listenOpen, setListenOpen] = useState(false)
  const [correcting, setCorrecting] = useState(false)
  const [selected, setSelected] = useState<number>()
  const editing = correcting && !locked

  const { tempo, changeTempo } = useSavedTempo(noteId)
  const playback = useScorePlayback(noteId, musicXml, transposition, tempo.bpm)
  // Corrected as on the paper, so both can be compared.
  const shown = useMemo(() => (editing ? musicXml : transposeMusicXml(musicXml, transposition)), [editing, musicXml, transposition])

  const toggleListen = () => {
    if (listenOpen) playback.stop()
    setListenOpen(!listenOpen)
  }
  const startCorrecting = () => {
    setSelected(undefined)
    setCorrecting(true)
  }

  return (
    <div className="space-y-4">
      <p className="text-muted-foreground text-sm">{t(isTransposed && !editing ? "scoreView.transposed" : "noteScore.check")}</p>
      <div className="flex flex-wrap gap-3">
        <Button onClick={() => navigate(`/play/note/${noteId}`)}>
          <Play className="mr-2 size-4" />
          {t("player.play")}
        </Button>
        <Button variant="outline" aria-expanded={listenOpen} onClick={toggleListen}>
          <Headphones className="mr-2 size-4" />
          {t("scorePlay.listen")}
        </Button>
        {!editing && (
          <>
            <Button variant="outline" aria-expanded={transposeOpen} onClick={() => setTransposeOpen((o) => !o)}>
              <ArrowDownUp className="mr-2 size-4" />
              {t("scoreView.transpose")}
            </Button>
            <Button variant="outline" disabled={locked} onClick={startCorrecting}>
              <Pencil className="mr-2 size-4" />
              {t("scoreEdit.start")}
            </Button>
            <ExportButton musicXml={musicXml} transposition={transposition} title={title} />
          </>
        )}
      </div>
      <div className="flex flex-wrap items-start gap-4">
        {listenOpen && <Panel><PlaybackControls playback={playback} bpm={tempo.bpm} onBpmChange={(bpm) => changeTempo({ ...tempo, bpm })} /></Panel>}
        {transposeOpen && !editing && <Panel><TranspositionControls value={transposition} onChange={setTransposition} /></Panel>}
      </div>
      <MusicXmlView
        musicXml={shown}
        label={t("noteScore.title")}
        playing={playback.notes}
        selected={editing ? selected : undefined}
        onPick={editing ? setSelected : undefined}
      />
      {editing && (
        <ScoreEditor draft={draft} selected={selected} transposed={isTransposed} onSelect={setSelected} onDone={() => setCorrecting(false)} />
      )}
    </div>
  )
}

const Panel = ({ children }: { children: ReactNode }) => <div className="w-full max-w-sm rounded-lg border p-4">{children}</div>
