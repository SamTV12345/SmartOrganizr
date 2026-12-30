import { useSyncExternalStore } from "react"
import { cn } from "@/src/lib/utils"
import type { Metronome } from "./metronome"

/** One dot per beat. Subscribes on its own, so a beat does not re-render the sheet music. */
export const BeatIndicator = ({ engine, beats, small }: { engine: Metronome; beats: number; small?: boolean }) => {
    const beat = useSyncExternalStore(engine.subscribe, engine.getBeat)
    return (
        <span className={cn("flex items-center justify-center", small ? "gap-1.5" : "gap-2")} data-testid="beats" data-beat={beat ?? ""}>
            {Array.from({ length: beats }, (_, i) => (
                <span
                    key={i}
                    className={cn(
                        "rounded-full border border-foreground/40",
                        small ? "h-3 w-3" : "h-4 w-4",
                        i === 0 && "border-2 border-primary",
                        beat === i ? (i === 0 ? "scale-125 bg-primary" : "scale-125 bg-foreground") : "bg-transparent",
                    )}
                />
            ))}
        </span>
    )
}
