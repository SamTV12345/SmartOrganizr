import { useState } from "react"
import { useTranslation } from "react-i18next"
import { X } from "lucide-react"
import { Button } from "@/components/ui/button"
import { MetronomeTab } from "./MetronomeTab"
import { ToggleRow } from "./ToggleRow"
import { TunerTab } from "./TunerTab"
import type { Transposition } from "./tuning"
import type { useMetronome } from "./useMetronome"

export interface PracticePrefs {
    muted: boolean
    a4: number
    transposition: Transposition
}

type Props = {
    metronome: ReturnType<typeof useMetronome>
    prefs: PracticePrefs
    onPrefsChange: (change: Partial<PracticePrefs>) => void
    onClose: () => void
}

/** Metronome and tuner next to the sheet music. Only the open tab uses the microphone. */
export const PracticePanel = ({ metronome, prefs, onPrefsChange, onClose }: Props) => {
    const { t } = useTranslation()
    const [tab, setTab] = useState<"metronome" | "tuner">("metronome")
    return (
        <div
            className="absolute right-3 top-14 max-h-[calc(100%-4.5rem)] w-80 max-w-[calc(100vw-1.5rem)] touch-manipulation overflow-y-auto rounded-lg border bg-background p-3 text-foreground shadow-xl"
            onPointerDown={(e) => e.stopPropagation()}
            onPointerUp={(e) => e.stopPropagation()}
            // Buttons must not take the focus, or a pedal sending Enter would press them.
            onMouseDown={(e) => {
                if (!(e.target instanceof HTMLInputElement)) e.preventDefault()
            }}
            role="region"
            aria-label={t("practiceTools.title")}
            data-testid="practice-panel"
        >
            <div className="mb-4 flex items-center gap-2">
                <div className="flex-1">
                    <ToggleRow
                        label={t("practiceTools.title")}
                        value={tab}
                        onChange={setTab}
                        options={[
                            { value: "metronome", label: t("practiceTools.metronome.title") },
                            { value: "tuner", label: t("practiceTools.tuner.title") },
                        ]}
                    />
                </div>
                <Button variant="ghost" size="icon-lg" aria-label={t("practiceTools.close")} onClick={onClose}>
                    <X />
                </Button>
            </div>
            {tab === "metronome" ? (
                <MetronomeTab metronome={metronome} muted={prefs.muted} onMutedChange={(muted) => onPrefsChange({ muted })} />
            ) : (
                <TunerTab
                    a4={prefs.a4}
                    transposition={prefs.transposition}
                    onA4Change={(a4) => onPrefsChange({ a4 })}
                    onTranspositionChange={(transposition) => onPrefsChange({ transposition })}
                />
            )}
        </div>
    )
}
