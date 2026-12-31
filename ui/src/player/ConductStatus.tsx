import { Radio } from "lucide-react"
import { useTranslation } from "react-i18next"
import { ToolbarButton } from "./ToolbarButton"
import type { useConduct } from "./useConduct"

type Conduct = ReturnType<typeof useConduct>
type Props = { conduct: Conduct; /** While drawing it must not catch the pen. */ passive: boolean }

/** Who turns the pages: always visible, because pieces open by themselves. */
export const ConductStatus = ({ conduct, passive }: Props) => {
    const { t } = useTranslation()
    const { conducting, conductor, following } = conduct
    if (!conducting && conductor === undefined) return null
    const look = `absolute bottom-4 left-4 inline-flex max-w-[45vw] items-center gap-2 rounded-full border bg-background/90 px-3 py-2 text-sm text-foreground shadow-md ${passive ? "pointer-events-none" : ""}`
    const icon = <Radio className={`size-4 shrink-0 ${conducting || following ? "text-primary" : "opacity-60"}`} />
    if (conducting) {
        return (
            <p role="status" className={look}>
                {icon}
                <span className="truncate">{t("conduct.conducting")}</span>
            </p>
        )
    }
    return (
        <button type="button" className={look} aria-pressed={following} onClick={conduct.toggleFollowing}>
            {icon}
            <span className="truncate">{t(following ? "conduct.following" : "conduct.follow", { name: conductor || t("conduct.somebody") })}</span>
        </button>
    )
}

/** Starts and ends conducting, for those who may. */
export const ConductButton = ({ conduct }: { conduct: Conduct }) => {
    const { t } = useTranslation()
    const { mayConduct, conducting, conductor } = conduct
    if (!mayConduct) return null
    const start = conductor ? "conduct.takeOver" : "conduct.start"
    return (
        <ToolbarButton label={t(conducting ? "conduct.stop" : start, { name: conductor })} onClick={conduct.toggleConducting}>
            <Radio className={`h-5 w-5 ${conducting ? "text-primary" : ""}`} />
        </ToolbarButton>
    )
}
