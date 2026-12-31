import { Download } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Button } from "@/components/ui/button"
import { exportFileName, exportMusicXml } from "./exportMusicXml"
import type { ScoreTransposition } from "./transpose"

type Props = { musicXml: string; transposition: ScoreTransposition; title: string }

/** Saves the notes as shown for MuseScore and other notation programs. */
export const ExportButton = ({ musicXml, transposition, title }: Props) => {
    const { t } = useTranslation()
    const save = () => {
        const file = new Blob([exportMusicXml(musicXml, transposition, title)], { type: "application/vnd.recordare.musicxml+xml" })
        const url = URL.createObjectURL(file)
        const link = document.createElement("a")
        link.href = url
        link.download = exportFileName(title, transposition, t(`practiceTools.tuner.transpositions.${transposition.to}`))
        link.click()
        URL.revokeObjectURL(url)
    }
    return (
        <Button variant="outline" title={t("scoreView.exportHint")} onClick={save}>
            <Download className="mr-2 size-4" />
            {t("scoreView.export")}
        </Button>
    )
}
