import { useState } from "react"
import { useTranslation } from "react-i18next"
import { useQueryClient } from "@tanstack/react-query"
import { $api } from "@/src/api/client"
import { ClubEventCard } from "@/src/components/club/ClubEventCard"
import type { ClubEventModel } from "@/src/models/ClubEvent"

/** Upcoming events of all the user's clubs. */
export const ClubEventsSection = () => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  // Stable for the component lifetime: recomputing on each render would change the
  // query key every render and trigger an infinite refetch loop.
  const [since] = useState(() => new Date().toISOString())
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
  const { data } = $api.useQuery("get", "/v1/club-events", {
    params: { query: { since } },
  })
  const events = (data as ClubEventModel[] | undefined) ?? []
  const isOpen = (event: ClubEventModel) => expanded[event.id] ?? event.id === events[0]?.id

  if (events.length === 0) {
    return <p className="text-muted-foreground py-10 text-center">{t("events.noClubEvents")}</p>
  }

  return (
    <div className="space-y-4">
      {events.map((event) => (
        <ClubEventCard
          key={event.id}
          event={event}
          open={isOpen(event)}
          onToggle={() => setExpanded((current) => ({ ...current, [event.id]: !isOpen(event) }))}
          past={false}
          canManage={false}
          mayEdit={false}
          mayRespond
          showClub
          onEdit={() => undefined}
          onChanged={() => queryClient.invalidateQueries({ queryKey: ["get", "/v1/club-events"] })}
        />
      ))}
    </div>
  )
}
