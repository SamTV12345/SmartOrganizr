import { useTranslation } from "react-i18next"
import { PlaybackControls } from "./PlaybackControls"
import { PlayerPanel } from "./PlayerPanel"
import type { ScorePlayback } from "./useScorePlayback"

type Props = { playback: ScorePlayback; bpm: number; onBpmChange: (bpm: number) => void; onClose: () => void }

/** Listening to read notes in the play mode. Playing goes on when the panel is closed. */
export const ListenPanel = ({ playback, bpm, onBpmChange, onClose }: Props) => {
    const { t } = useTranslation()
    return (
        <PlayerPanel title={t("scorePlay.playback")} onClose={onClose}>
            <PlaybackControls playback={playback} bpm={bpm} onBpmChange={onBpmChange} />
        </PlayerPanel>
    )
}
