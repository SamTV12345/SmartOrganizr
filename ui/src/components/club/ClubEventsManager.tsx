import { useState } from "react"
import { useSearchParams } from "react-router-dom"
import { useTranslation } from "react-i18next"
import { useQueryClient } from "@tanstack/react-query"
import { Plus } from "lucide-react"
import { $api } from "@/src/api/client"
import { Button } from "@/components/ui/button"
import { ClubEventCard } from "@/src/components/club/ClubEventCard"
import { ClubEventFormDialog } from "@/src/components/club/ClubEventFormDialog"
import type { ClubEventModel } from "@/src/models/ClubEvent"

type Props = {
  clubId: string
  canManage: boolean
  /** Registerführer: may manage only the events of mySectionId. */
  canManageSectionEvents?: boolean
  mySectionId?: string
}

export const ClubEventsManager = ({
  clubId,
  canManage,
  canManageSectionEvents = false,
  mySectionId = "",
}: Props) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [showPast, setShowPast] = useState(false)
  // Stable per mode: a recomputed timestamp would change the query key on every
  // render and spin the refetch loop.
  const [now] = useState(() => new Date().toISOString())
  const [pastSince] = useState(() => {
    const from = new Date()
    from.setMonth(from.getMonth() - 6)
    return from.toISOString()
  })
  const since = showPast ? pastSince : now
  // "new" or the event being edited; null keeps the form closed.
  const [editing, setEditing] = useState<ClubEventModel | "new" | null>(null)
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
  // Links from the start page point at one event.
  const linkedEvent = useSearchParams()[0].get("event")
  const mayEdit = canManage || canManageSectionEvents

  const { data } = $api.useQuery("get", "/v1/clubs/{clubId}/events", {
    params: { path: { clubId }, query: { since } },
  })
  const events = ((data as ClubEventModel[] | undefined) ?? [])
    // The "past" request has no upper bound, so upcoming events would show up in it too.
    .filter((event) => !showPast || event.startDate < now)
    .sort((a, b) => {
      const at = new Date(a.startDate).getTime()
      const bt = new Date(b.startDate).getTime()
      return showPast ? bt - at : at - bt
    })

  // One request for the whole list; the server only answers club managers.
  const { data: lineupData } = $api.useQuery(
    "get",
    "/v1/clubs/{clubId}/lineup",
    { params: { path: { clubId } } },
    { enabled: canManage && !showPast },
  )
  const lineupByEvent = new Map((lineupData ?? []).map((lineup) => [lineup.eventId, lineup]))

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/club-events"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/lineup"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events/{eventId}/lineup"] })
  }

  // The next event is open from the start; everything else on demand.
  const isOpen = (event: ClubEventModel) =>
    expanded[event.id] ?? (!showPast && event.id === (linkedEvent ?? events[0]?.id))

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex gap-2">
          {[false, true].map((past) => (
            <Button
              key={String(past)}
              variant={showPast === past ? "secondary" : "ghost"}
              aria-pressed={showPast === past}
              onClick={() => setShowPast(past)}
            >
              {t(past ? "clubEvents.past" : "clubEvents.upcoming")}
            </Button>
          ))}
        </div>
        {mayEdit && (
          <Button onClick={() => setEditing("new")}>
            <Plus /> {t("clubEvents.create")}
          </Button>
        )}
      </div>

      {editing && (
        <ClubEventFormDialog
          clubId={clubId}
          event={editing === "new" ? undefined : editing}
          // A Registerführer may only ever target their own section.
          boundSectionId={canManage ? undefined : mySectionId}
          onClose={() => setEditing(null)}
          onSaved={invalidate}
        />
      )}

      {data && events.length === 0 && (
        <p className="text-muted-foreground py-10 text-center">{t("clubEvents.card.empty")}</p>
      )}
      {events.map((event) => (
        <ClubEventCard
          key={event.id}
          event={event}
          open={isOpen(event)}
          onToggle={() => setExpanded((current) => ({ ...current, [event.id]: !isOpen(event) }))}
          past={showPast}
          canManage={canManage}
          mayEdit={mayEdit}
          mayRespond={!showPast && (!event.sectionId || event.sectionId === mySectionId)}
          lineup={showPast || event.cancelled ? undefined : lineupByEvent.get(event.id)}
          onEdit={() => setEditing(event)}
          onChanged={invalidate}
        />
      ))}
    </div>
  )
}
