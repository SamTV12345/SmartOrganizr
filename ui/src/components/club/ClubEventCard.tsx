import { useEffect, useRef, useState, type ReactNode } from "react"
import { Link, useSearchParams } from "react-router-dom"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import { BellRing, ChevronDown, Pencil, Play, Trash2, Undo2, Users } from "lucide-react"
import { $api, http as axios } from "@/src/api/client"
import type { EventLineup } from "@/src/api/types"
import { apiURL } from "@/src/Keycloak"
import { Button, buttonVariants } from "@/components/ui/button"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { ClubEventResponseControls } from "@/src/components/ClubEventResponseControls"
import { LineupCheck } from "@/src/components/club/LineupCheck"
import { RehearsalPrepToggle } from "@/src/components/club/RehearsalPrepSection"
import { ClubSubstitutesPanel } from "@/src/components/club/ClubSubstitutesPanel"
import { useDateFormat } from "@/src/hooks/useDateFormat"
import { cn } from "@/src/lib/utils"
import type { ClubEventModel } from "@/src/models/ClubEvent"

type Props = {
  event: ClubEventModel
  open: boolean
  onToggle: () => void
  past: boolean
  canManage: boolean
  mayEdit: boolean
  /** Section events only take answers from their own section. */
  mayRespond: boolean
  lineup?: EventLineup
  /** For lists that mix events of several clubs. */
  showClub?: boolean
  onEdit: () => void
  onChanged: () => void
}

export const ClubEventCard = ({ event, open, onToggle, showClub = false, ...details }: Props) => {
  const { t } = useTranslation()
  const { formatDateParts } = useDateFormat()
  const date = formatDateParts(event.startDate)
  const detailsId = `event-details-${event.id}`
  const card = useRef<HTMLElement>(null)
  const linked = useSearchParams()[0].get("event") === event.id
  useEffect(() => {
    if (linked) card.current?.scrollIntoView({ block: "start" })
  }, [linked])

  return (
    <article ref={card} className="bg-card scroll-mt-4 overflow-hidden rounded-2xl border" data-testid="club-event">
      <div className="relative flex flex-wrap items-center gap-x-5 gap-y-3 p-4 pr-14 sm:p-5 sm:pr-16">
        <div
          className={cn(
            "w-16 shrink-0 rounded-xl py-1.5 text-center text-sm font-semibold",
            event.eventType === "CONCERT" ? "bg-brass text-brass-foreground" : "bg-accent text-accent-foreground",
          )}
        >
          <span className="block">{date.weekdayShort}</span>
          <span className="font-heading block text-2xl leading-none font-extrabold">{date.day}</span>
          <span className="block">{date.monthShort}</span>
          {date.year && <span className="block text-xs">{date.year}</span>}
        </div>
        <div className="min-w-0 flex-1 basis-40">
          <h3 className={cn("text-lg leading-snug font-bold break-words", event.cancelled && "line-through")}>
            {/* Stretched over the whole header, so all of it can be tapped. */}
            <button
              type="button"
              aria-expanded={open}
              aria-controls={detailsId}
              onClick={onToggle}
              className="focus-visible:after:ring-ring cursor-pointer text-left outline-none after:absolute after:inset-0 after:rounded-2xl focus-visible:after:ring-2 focus-visible:after:ring-inset"
            >
              {event.summary}
            </button>
          </h3>
          <Facts event={event} showClub={showClub} />
          {event.cancelled && <p className="text-destructive font-semibold">{t("clubEvents.cancelled")}</p>}
        </div>
        <Answers event={event} />
        <ChevronDown
          aria-hidden="true"
          className={cn("text-muted-foreground absolute top-9 right-5 size-5 transition-transform motion-reduce:transition-none", open && "rotate-180")}
        />
      </div>
      {open && (
        <div id={detailsId} className="border-t p-4 sm:p-5">
          <EventDetails event={event} {...details} />
        </div>
      )}
    </article>
  )
}

/** Time, place and what the event belongs to, in one line. */
const Facts = ({ event, showClub }: { event: ClubEventModel; showClub: boolean }) => {
  const { t } = useTranslation()
  const { formatTimeRange } = useDateFormat()
  const series = event.seriesCount
    ? t("clubEvents.seriesCount", { count: event.seriesCount })
    : t("clubEvents.series")
  const facts = [
    t(`clubEvents.type.${event.eventType}`),
    formatTimeRange(event.startDate, event.endDate),
    event.location,
    showClub && event.clubName,
    event.sectionName,
    event.seriesId && series,
  ]
  return <p className="text-muted-foreground text-[15px]">{facts.filter(Boolean).join(", ")}</p>
}

/** Bar with yes / maybe / no / open, spelled out below. */
const Answers = ({ event }: { event: ClubEventModel }) => {
  const { t } = useTranslation()
  const parts = [
    { key: "yesShort", count: event.yesCount, color: "bg-ok" },
    { key: "maybeShort", count: event.maybeCount, color: "bg-brass" },
    { key: "noShort", count: event.noCount, color: "bg-destructive" },
    { key: "openShort", count: event.undecidedCount, color: "bg-transparent" },
  ]
  return (
    <div className="w-full sm:w-76">
      <div className="bg-muted flex h-2 overflow-hidden rounded-full" aria-hidden="true">
        {parts.map((part) => part.count > 0 && <span key={part.key} className={part.color} style={{ flexGrow: part.count }} />)}
      </div>
      <p className="text-muted-foreground mt-1.5 text-sm">
        {parts
          .filter((part) => part.count > 0 || part.key === "yesShort")
          .map((part) => `${part.count}\u00a0${t(`clubEvents.card.${part.key}`)}`)
          .join(", ")}
      </p>
    </div>
  )
}

const Column = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="min-w-0 space-y-2.5">
    <h4 className="font-bold">{title}</h4>
    {children}
  </section>
)

const isUpcoming = (event: ClubEventModel, past: boolean) => !past && !event.cancelled

const EventDetails = ({
  event,
  past,
  canManage,
  mayEdit,
  mayRespond,
  lineup,
  onEdit,
  onChanged,
}: Omit<Props, "open" | "onToggle" | "showClub">) => {
  const { t } = useTranslation()
  const { clubId, id: eventId } = event
  const path = { params: { path: { clubId, eventId } } }
  const upcoming = isUpcoming(event, past)
  const canRemind = canManage && upcoming && event.undecidedCount > 0

  return (
    <div className="space-y-6">
      {event.description && <p className="max-w-prose whitespace-pre-wrap wrap-anywhere">{event.description}</p>}
      {mayRespond && upcoming && (
        <Column title={t("clubEvents.card.myAnswer")}>
          <ClubEventResponseControls event={event} />
        </Column>
      )}
      <div className="grid gap-6 lg:grid-cols-2 lg:gap-10">
        <Column title={t("clubEvents.card.lineupTitle")}>
          <ExpectedBadge clubId={clubId} eventId={eventId} />
          {lineup && <LineupCheck clubId={clubId} lineup={lineup} />}
          <AttendanceToggle clubId={clubId} eventId={eventId} />
          {canRemind && <RemindButton clubId={clubId} eventId={eventId} />}
        </Column>
        <Column title={t("clubEvents.card.program")}>
          <Program clubId={clubId} eventId={eventId} />
        </Column>
      </div>
      <div className="space-y-1">
        <RehearsalPrepToggle clubId={clubId} eventId={eventId} canManage={canManage} />
        {canManage && <ClubSubstitutesPanel clubId={clubId} event={event} />}
      </div>
      {mayEdit && <ManageActions event={event} path={path} onEdit={onEdit} onChanged={onChanged} />}
    </div>
  )
}

type ManageProps = {
  event: ClubEventModel
  path: { params: { path: { clubId: string; eventId: string } } }
  onEdit: () => void
  onChanged: () => void
}

const ManageActions = ({ event, path, onEdit, onChanged }: ManageProps) => {
  const { t } = useTranslation()
  const options = { onSuccess: onChanged }
  const cancel = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/cancel", options)
  const reinstate = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/reinstate", options)
  const remove = $api.useMutation("delete", "/v1/clubs/{clubId}/events/{eventId}", options)
  const removeSeries = $api.useMutation("delete", "/v1/clubs/{clubId}/events/{eventId}/series", options)

  return (
    <div className="flex flex-wrap gap-2 border-t pt-4">
      <Button variant="outline" onClick={onEdit}>
        <Pencil /> {t("clubEvents.edit")}
      </Button>
      {event.cancelled ? (
        <Button variant="outline" disabled={reinstate.isPending} onClick={() => reinstate.mutate(path)}>
          <Undo2 /> {t("clubEvents.reinstate")}
        </Button>
      ) : (
        <Button variant="outline" disabled={cancel.isPending} onClick={() => cancel.mutate(path)}>
          {t("clubEvents.cancel-event")}
        </Button>
      )}
      <ConfirmDelete
        label={t("clubEvents.delete")}
        question={t("clubEvents.delete-confirm")}
        onConfirm={() => remove.mutate(path)}
      />
      {event.seriesId && (
        <ConfirmDelete
          label={t("clubEvents.delete-series")}
          question={t("clubEvents.delete-series-confirm")}
          onConfirm={() => removeSeries.mutate(path)}
        />
      )}
    </div>
  )
}

const ConfirmDelete = ({ label, question, onConfirm }: { label: string; question: string; onConfirm: () => void }) => {
  const { t } = useTranslation()
  return (
    <AlertDialog>
      <AlertDialogTrigger render={<Button variant="ghost" className="text-destructive" />}>
        <Trash2 /> {label}
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{label}</AlertDialogTitle>
          <AlertDialogDescription>{question}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
          <AlertDialogAction onClick={onConfirm}>{label}</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

const Program = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const { data } = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/program", {
    params: { path: { clubId, eventId } },
  })
  const entries = data ?? []
  return (
    <>
      {data && entries.length === 0 && <p className="text-muted-foreground">{t("clubEvents.card.programEmpty")}</p>}
      {entries.length > 0 && (
        <ol className="space-y-1.5">
          {entries.map((entry, index) => (
            <li key={entry.id ?? index} className="flex justify-between gap-4">
              <span className="min-w-0 break-words">{entry.title}</span>
              {!!entry.durationMinutes && (
                <span className="text-muted-foreground shrink-0">
                  {t("clubEvents.card.minutes", { count: entry.durationMinutes })}
                </span>
              )}
            </li>
          ))}
        </ol>
      )}
      <div className="flex flex-wrap gap-2">
        <Link to={`/clubs/${clubId}?section=programm&event=${eventId}`} className={cn(buttonVariants({ variant: "outline" }))}>
          {t("clubEvents.card.programEdit")}
        </Link>
        {entries.length > 0 && (
          <Link to={`/play/event/${clubId}/${eventId}`} className={cn(buttonVariants({ variant: "outline" }))}>
            <Play /> {t("clubEvents.card.play")}
          </Link>
        )}
      </div>
    </>
  )
}

type MatrixProps = { clubId: string; eventId: string }

/** Reminds every member without an answer; the server skips anyone reminded in the last 12 h. */
const RemindButton = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const remind = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/remind")
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        variant="outline"
        disabled={remind.isPending}
        onClick={() => remind.mutate({ params: { path: { clubId, eventId } } })}
        data-testid="remind-open"
      >
        <BellRing className="size-4" />
        {t("reminders.remindNow")}
      </Button>
      {remind.data && (
        <span className="text-sm text-muted-foreground" role="status">
          {remind.data.sent > 0 ? t("reminders.sent", { count: remind.data.sent }) : t("reminders.noneSent")}
        </span>
      )}
      {remind.isError && <span className="text-sm text-destructive">{t("reminders.failed")}</span>}
    </div>
  )
}

/* The matrix used to load with every event card — 20 events meant 20 requests,
   most of them empty for anyone outside the leadership. The counts already ride
   along in the event DTO, so the per-member rows belong behind a click. */
const AttendanceToggle = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  if (!open) {
    return (
      <Button variant="ghost" className="-ml-2 px-2" onClick={() => setOpen(true)}>
        <Users className="size-4" />
        {t("clubEvents.showResponses")}
      </Button>
    )
  }
  return <AttendanceMatrix clubId={clubId} eventId={eventId} />
}

// "erwartet X/Y" — expected attendance inferred from RSVPs + absences. Uses the
// http shim since the availability endpoint isn't in the typed schema.
// Only the expanded cards ask for it, so a long list stays cheap.
const ExpectedBadge = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const { data } = useQuery({
    queryKey: ["club-availability", clubId, eventId],
    queryFn: async () =>
      (
        await axios.get<{ expectedCount: number; totalCount: number }>(
          `${apiURL}/v1/clubs/${clubId}/events/${eventId}/availability`,
        )
      ).data,
  })
  if (!data) return null
  return (
    <p>
      {t("clubEvents.expected")}: {data.expectedCount}/{data.totalCount}
    </p>
  )
}

const AttendanceMatrix = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const { data } = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/attendance", {
    params: { path: { clubId, eventId } },
  })
  // Server filters visibility: rows may contain only the caller's own row (or
  // nothing), and reason is "" when reason_visibility hides it. Render only
  // what is present.
  const rows = data?.rows ?? []
  if (rows.length === 0) return null
  return (
    <ul className="space-y-1">
      {rows.map((r) => (
        <li key={r.userId} className="flex justify-between gap-2">
          <span>{r.displayName}</span>
          <span className="text-muted-foreground text-right">
            {r.status ? t(`clubEvents.status.${r.status}`) : ""}
            {r.reason ? ` · ${r.reason}` : ""}
          </span>
        </li>
      ))}
    </ul>
  )
}
