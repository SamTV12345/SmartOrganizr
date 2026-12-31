import { $api } from "@/src/api/client";
import {useKeycloak} from "@/src/Keycloak/useKeycloak";
import {EventModel, StatusModel} from "@/src/models/EventModel";
import {useTranslation} from "react-i18next";
import {EventCard} from "@/src/components/EventCard";
import {Card, CardContent} from "@/components/ui/card";
import {useState} from "react";
import {EventDetailDialog} from "@/src/components/EventDetailDialog";
import {ClubEventsSection} from "@/src/components/ClubEventsSection";
import {Button} from "@/components/ui/button";

export const EventView = ()=> {
  const user = useKeycloak()
  const {t} = useTranslation()
  const [selectedEvent, setSelectedEvent] = useState<EventModel | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  // Stable for the component lifetime: recomputing on each render would change the
  // query key every render and trigger an infinite refetch loop.
  const [since] = useState(() => new Date().toISOString())
  const [chosenTab, setTab] = useState<"feed" | "club" | null>(null)

  const {data} = $api.useQuery("get", "/v1/events/{userId}", {
    params: {
      path: { userId: user.subject ?? "" },
      query: { since },
    },
  })

  const events = ((data as EventModel[] | undefined) ?? []).slice().sort((a, b) => {
    const aTime = a.startDate ? new Date(a.startDate).getTime() : Number.MAX_SAFE_INTEGER
    const bTime = b.startDate ? new Date(b.startDate).getTime() : Number.MAX_SAFE_INTEGER
    return aTime - bTime
  })

  // Without a synced feed the club events are what there is to see.
  const tab = chosenTab ?? (data && events.length === 0 ? "club" : "feed")

  const acceptedCount = events.filter((event) => event.status === StatusModel.Ok).length
  const declinedCount = events.filter((event) => event.status === StatusModel.Deny).length
  const openCount = events.filter((event) => event.status === StatusModel.NotYetDecided).length

  return (
    <section className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
      <header>
        <h1 className="text-3xl font-bold md:text-4xl">{t('my-dates')}</h1>
        <p className="text-muted-foreground mt-1">{t('event-current')}</p>
      </header>

      <div className="flex gap-2">
        {(["feed", "club"] as const).map((value) => (
          <Button
            key={value}
            variant={tab === value ? "secondary" : "ghost"}
            aria-pressed={tab === value}
            onClick={() => setTab(value)}
          >
            {t(value === "feed" ? "synced-feed" : "club-events")}
          </Button>
        ))}
      </div>

      {tab === "feed" && (
        <>
      <p className="text-muted-foreground">
        {t("events.total")}: {events.length} · {t("events.accepted")}: {acceptedCount} · {t("events.openOrDeclined")}: {openCount + declinedCount}
      </p>

      {events.length === 0 ? (
        <Card>
          <CardContent className="text-muted-foreground py-10 text-center">
            {t("events.noneFound")}
          </CardContent>
        </Card>
      ) : (
        <main className="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-3">
          {events.map((event) => (
            <EventCard
              event={event}
              key={event.uid}
              onClick={() => {
                setSelectedEvent(event)
                setDetailOpen(true)
              }}
            />
          ))}
        </main>
      )}
        </>
      )}

      {tab === "club" && <ClubEventsSection />}

      <EventDetailDialog
        event={selectedEvent}
        open={detailOpen}
        onOpenChange={(open) => {
          setDetailOpen(open)
          if (!open) {
            setSelectedEvent(null)
          }
        }}
      />
    </section>
  )
}
