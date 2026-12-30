import { useState } from "react"
import { useTranslation } from "react-i18next"
import { CircleCheck, TriangleAlert } from "lucide-react"
import { $api } from "@/src/api/client"
import type { EventLineup, LineupSection } from "@/src/api/types"
import { Button } from "@/components/ui/button"
import { groupByAnswer, hasLineupCheck, lineupIssues } from "@/src/utils/Lineup"

const STATUS_COLOR = {
  OK: "text-green-700 dark:text-green-400",
  UNSURE: "text-amber-700 dark:text-amber-400",
  MISSING: "text-red-700 dark:text-red-400",
} as const

type Props = { clubId: string; lineup: EventLineup }

/** Warning per event for the club's managers; names load on demand. */
export const LineupCheck = ({ clubId, lineup }: Props) => {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  if (!hasLineupCheck(lineup)) return null
  const issues = lineupIssues(lineup.sections)

  return (
    <div className="space-y-2 rounded-md border p-2" data-testid="lineup-check">
      <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
        <p className="flex min-w-0 items-start gap-2 text-sm font-medium">
          {issues.length === 0 ? (
            <>
              <CircleCheck className={`mt-0.5 size-4 shrink-0 ${STATUS_COLOR.OK}`} />
              {t("lineup.ok")}
            </>
          ) : (
            <>
              <TriangleAlert className={`mt-0.5 size-4 shrink-0 ${STATUS_COLOR[issues[0].status ?? "UNSURE"]}`} />
              <span>
                {issues.map((section, index) => (
                  <span key={section.sectionId}>
                    {index > 0 && ", "}
                    <span className={STATUS_COLOR[section.status ?? "UNSURE"]}>
                      {t(section.status === "MISSING" ? "lineup.missing" : "lineup.unsure", {
                        section: section.sectionName,
                      })}
                    </span>
                  </span>
                ))}
              </span>
            </>
          )}
        </p>
        <Button variant="ghost" size="sm" className="-mx-2 px-2" aria-expanded={open} onClick={() => setOpen(!open)}>
          {t(open ? "lineup.hide" : "lineup.details")}
        </Button>
      </div>
      {open && <LineupDetails clubId={clubId} lineup={lineup} />}
    </div>
  )
}

const LineupDetails = ({ clubId, lineup }: Props) => {
  const { t } = useTranslation()
  const { data, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/lineup", {
    params: { path: { clubId, eventId: lineup.eventId } },
  })
  // The numbers are already there; the names follow with the detail request.
  const shown = data ?? lineup

  return (
    <div className="space-y-2">
      <ul className="divide-y text-sm">
        {shown.sections.map((section) => (
          <SectionRow key={section.sectionId} section={section} />
        ))}
      </ul>
      {isError && <p className="text-xs text-red-600">{t("lineup.loadFailed")}</p>}
      {shown.namesHidden && <p className="text-muted-foreground text-xs">{t("lineup.namesHidden")}</p>}
      {shown.unassignedCount > 0 && (
        <p className="text-muted-foreground text-xs">{t("lineup.unassigned", { count: shown.unassignedCount })}</p>
      )}
    </div>
  )
}

const SectionRow = ({ section }: { section: LineupSection }) => {
  const { t } = useTranslation()
  return (
    <li className="space-y-1 py-2" data-testid="lineup-section">
      <p className="flex flex-wrap items-baseline gap-x-2">
        <span className="font-medium">{section.sectionName}</span>
        {section.status && (
          <span className={`text-xs font-medium ${STATUS_COLOR[section.status]}`}>
            {t(`lineup.status.${section.status}`)}
          </span>
        )}
        <span className="text-muted-foreground text-xs">
          {section.minLineup ? t("lineup.min", { count: section.minLineup }) : t("lineup.noMin")}
        </span>
      </p>
      <p className="text-xs">
        {[
          t("lineup.count.yes", { count: section.yesCount }),
          t("lineup.count.maybe", { count: section.maybeCount }),
          t("lineup.count.open", { count: section.openCount }),
          t("lineup.count.no", { count: section.noCount }),
        ]
          // Keep number and word together when the line wraps.
          .map((count) => count.replace(" ", "\u00a0"))
          .join(" · ")}
      </p>
      {groupByAnswer(section.members ?? []).map(({ answer, names }) => (
        <p key={answer} className="text-muted-foreground text-xs">
          {t(`lineup.answer.${answer}`)}: {names.join(", ")}
        </p>
      ))}
    </li>
  )
}
