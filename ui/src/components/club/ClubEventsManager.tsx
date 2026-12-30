import { useState } from "react"
import { $api } from "@/src/api/client"
import { useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { format } from "date-fns"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Label } from "@/components/ui/label"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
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
import { Pencil, Trash2, Undo2, Users, BellRing } from "lucide-react"
import type { ClubEventModel } from "@/src/models/ClubEvent"
import type { ClubSection } from "@/src/api/types"
import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import { useQuery } from "@tanstack/react-query"
import { useDateFormat } from "@/src/hooks/useDateFormat"
import { RehearsalPrepToggle } from "@/src/components/club/RehearsalPrepSection"
import { LineupCheck } from "@/src/components/club/LineupCheck"
import { ClubSubstitutesPanel } from "@/src/components/club/ClubSubstitutesPanel"

type Props = {
  clubId: string
  canManage: boolean
  /** Registerführer: may manage only the events of mySectionId. */
  canManageSectionEvents?: boolean
  mySectionId?: string
}

const EVENT_TYPES = ["REHEARSAL", "CONCERT", "OTHER"] as const
type EventType = (typeof EVENT_TYPES)[number]

const REPEAT_FREQUENCIES = ["NONE", "WEEKLY", "BIWEEKLY", "MONTHLY"] as const
type RepeatFrequency = (typeof REPEAT_FREQUENCIES)[number]

const toLocalInput = (iso: string) => {
  try {
    return format(new Date(iso), "yyyy-MM-dd'T'HH:mm")
  } catch {
    return ""
  }
}

type FormState = {
  summary: string
  eventType: EventType
  startDate: string
  endDate: string
  location: string
  description: string
  sectionId: string // "" = whole club
  repeatFrequency: RepeatFrequency // NONE = single event
  repeatUntil: string
}

const emptyForm: FormState = {
  summary: "",
  eventType: "REHEARSAL",
  startDate: "",
  endDate: "",
  location: "",
  description: "",
  sectionId: "",
  repeatFrequency: "NONE",
  repeatUntil: "",
}

export const ClubEventsManager = ({
  clubId,
  canManage,
  canManageSectionEvents = false,
  mySectionId = "",
}: Props) => {
  const { t } = useTranslation()
  const { formatDateTime } = useDateFormat()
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
  // A Registerführer may only ever target their own section, so the form starts
  // there and the select stays locked.
  const sectionBound = !canManage && canManageSectionEvents
  const [form, setForm] = useState<FormState>(
    sectionBound ? { ...emptyForm, sectionId: mySectionId } : emptyForm
  )
  const [editingId, setEditingId] = useState<string | null>(null)
  const mayEdit = canManage || canManageSectionEvents

  const { data } = $api.useQuery("get", "/v1/clubs/{clubId}/events", {
    params: { path: { clubId }, query: { since } },
  })
  const events = ((data as ClubEventModel[] | undefined) ?? [])
    .slice()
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

  const { data: sectionsData } = useQuery<ClubSection[]>({
    queryKey: ["club-sections", clubId],
    queryFn: async () => (await axios.get<ClubSection[]>(`${apiURL}/v1/clubs/${clubId}/sections`)).data,
  })
  const sections = sectionsData ?? []

  const set = <K extends keyof FormState>(key: K, value: FormState[K]) =>
    setForm((f) => ({ ...f, [key]: value }))

  const resetForm = () => {
    setForm(sectionBound ? { ...emptyForm, sectionId: mySectionId } : emptyForm)
    setEditingId(null)
  }

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/club-events"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/lineup"] })
    queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events/{eventId}/lineup"] })
  }

  const create = $api.useMutation("post", "/v1/clubs/{clubId}/events", {
    onSuccess: () => {
      resetForm()
      invalidate()
    },
  })

  const update = $api.useMutation("put", "/v1/clubs/{clubId}/events/{eventId}", {
    onSuccess: () => {
      resetForm()
      invalidate()
    },
  })

  const cancel = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/cancel", {
    onSuccess: invalidate,
  })

  const reinstate = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/reinstate", {
    onSuccess: invalidate,
  })

  const remove = $api.useMutation("delete", "/v1/clubs/{clubId}/events/{eventId}", {
    onSuccess: invalidate,
  })

  const removeSeries = $api.useMutation("delete", "/v1/clubs/{clubId}/events/{eventId}/series", {
    onSuccess: invalidate,
  })

  const startEdit = (event: ClubEventModel) => {
    setEditingId(event.id)
    setForm({
      summary: event.summary,
      eventType: event.eventType,
      startDate: toLocalInput(event.startDate),
      endDate: event.endDate ? toLocalInput(event.endDate) : "",
      location: event.location ?? "",
      description: event.description ?? "",
      sectionId: event.sectionId ?? "",
      // Series editing is out of scope: edits always target the single occurrence.
      repeatFrequency: "NONE",
      repeatUntil: "",
    })
  }

  const isSaving = create.isPending || update.isPending
  const isRepeating = !editingId && form.repeatFrequency !== "NONE"
  const canSubmit =
    form.summary.trim() !== "" &&
    form.startDate !== "" &&
    (!isRepeating || form.repeatUntil !== "") &&
    !isSaving

  const onSubmit = () => {
    const body = {
      summary: form.summary,
      eventType: form.eventType,
      startDate: new Date(form.startDate).toISOString(),
      endDate: form.endDate ? new Date(form.endDate).toISOString() : undefined,
      location: form.location.trim() || undefined,
      description: form.description.trim() || undefined,
      sectionId: form.sectionId || undefined,
      repeat: isRepeating
        ? {
            frequency: form.repeatFrequency,
            // End of the chosen day so the last matching occurrence is included.
            until: new Date(`${form.repeatUntil}T23:59:59`).toISOString(),
          }
        : undefined,
    }
    if (editingId) {
      update.mutate({ params: { path: { clubId, eventId: editingId } }, body })
    } else {
      create.mutate({ params: { path: { clubId } }, body })
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex gap-2">
        <Button
          variant={showPast ? "outline" : "default"}
          size="sm"
          onClick={() => setShowPast(false)}
        >
          {t("clubEvents.upcoming")}
        </Button>
        <Button
          variant={showPast ? "default" : "outline"}
          size="sm"
          onClick={() => setShowPast(true)}
        >
          {t("clubEvents.past")}
        </Button>
      </div>
      {mayEdit && !showPast && (
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-base">
              {editingId ? t("clubEvents.edit") : t("clubEvents.create")}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {editingId && events.some((e) => e.id === editingId && e.seriesId) && (
              <p className="bg-muted text-muted-foreground rounded-md p-2 text-sm">
                {t("clubEvents.seriesEditHint")}
              </p>
            )}
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="grid gap-2">
                <Label htmlFor="event-summary">{t("clubEvents.field.summary")}</Label>
                <Input
                  id="event-summary"
                  value={form.summary}
                  onChange={(e) => set("summary", e.target.value)}
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="event-type">{t("clubEvents.field.type")}</Label>
                <Select
                  value={form.eventType}
                  onValueChange={(value) => set("eventType", value as EventType)}
                >
                  <SelectTrigger id="event-type" className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {EVENT_TYPES.map((type) => (
                      <SelectItem key={type} value={type}>
                        {t(`clubEvents.type.${type}`)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              {sections.length > 0 && (
                <div className="grid gap-2">
                  <Label htmlFor="event-section">{t("clubEvents.field.section")}</Label>
                  <Select
                    value={form.sectionId || "__all__"}
                    disabled={sectionBound}
                    onValueChange={(value) => set("sectionId", value && value !== "__all__" ? value : "")}
                  >
                    <SelectTrigger id="event-section" className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {/* A Registerführer has no club-wide option: those events
                          concern members they do not lead. */}
                      {!sectionBound && (
                        <SelectItem value="__all__">{t("clubEvents.wholeClub")}</SelectItem>
                      )}
                      {sections
                        .filter((section) => !sectionBound || section.id === mySectionId)
                        .map((section) => (
                          <SelectItem key={section.id} value={section.id ?? ""}>
                            {section.name}
                          </SelectItem>
                        ))}
                    </SelectContent>
                  </Select>
                  {sectionBound && (
                    <p className="text-muted-foreground text-xs">{t("clubEvents.sectionBoundHint")}</p>
                  )}
                </div>
              )}
              <div className="grid gap-2">
                <Label htmlFor="event-start">{t("clubEvents.field.start")}</Label>
                <Input
                  id="event-start"
                  type="datetime-local"
                  value={form.startDate}
                  onChange={(e) => set("startDate", e.target.value)}
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="event-end">{t("clubEvents.field.end")}</Label>
                <Input
                  id="event-end"
                  type="datetime-local"
                  value={form.endDate}
                  onChange={(e) => set("endDate", e.target.value)}
                />
              </div>
              {!editingId && (
                <div className="grid gap-2">
                  <Label htmlFor="event-repeat">{t("clubEvents.repeat.label")}</Label>
                  <Select
                    value={form.repeatFrequency}
                    onValueChange={(value) => set("repeatFrequency", value as RepeatFrequency)}
                  >
                    <SelectTrigger id="event-repeat" className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {REPEAT_FREQUENCIES.map((frequency) => (
                        <SelectItem key={frequency} value={frequency}>
                          {t(`clubEvents.repeat.${frequency}`)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}
              {isRepeating && (
                <div className="grid gap-2">
                  <Label htmlFor="event-repeat-until">{t("clubEvents.repeat.until")}</Label>
                  <Input
                    id="event-repeat-until"
                    type="date"
                    value={form.repeatUntil}
                    onChange={(e) => set("repeatUntil", e.target.value)}
                  />
                </div>
              )}
            </div>
            <div className="grid gap-2">
              <Label htmlFor="event-location">{t("clubEvents.field.location")}</Label>
              <Input
                id="event-location"
                value={form.location}
                onChange={(e) => set("location", e.target.value)}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="event-description">{t("clubEvents.field.description")}</Label>
              <Textarea
                id="event-description"
                rows={3}
                value={form.description}
                onChange={(e) => set("description", e.target.value)}
              />
            </div>
            <div className="flex gap-2">
              <Button onClick={onSubmit} disabled={!canSubmit}>
                {t("save")}
              </Button>
              {editingId && (
                <Button variant="outline" onClick={resetForm}>
                  {t("cancel")}
                </Button>
              )}
            </div>
          </CardContent>
        </Card>
      )}

      {events.map((event) => (
        <Card key={event.id}>
          <CardHeader className="pb-2">
            <div className="flex items-start justify-between gap-2">
              <CardTitle className="text-base">
                {event.summary}{" "}
                <span className="text-muted-foreground text-xs">
                  {t(`clubEvents.type.${event.eventType}`)}
                </span>{" "}
                {event.sectionName ? (
                  <span className="bg-muted text-muted-foreground rounded px-1.5 py-0.5 text-xs">
                    {event.sectionName}
                  </span>
                ) : null}{" "}
                {event.seriesId ? (
                  <span className="bg-muted text-muted-foreground rounded px-1.5 py-0.5 text-xs">
                    {event.seriesCount
                      ? t("clubEvents.seriesCount", { count: event.seriesCount })
                      : t("clubEvents.series")}
                  </span>
                ) : null}{" "}
                {event.cancelled ? (
                  <span className="text-red-600">{t("clubEvents.cancelled")}</span>
                ) : null}
              </CardTitle>
              {mayEdit && (
                <div className="flex gap-1">
                  <Button variant="ghost" size="sm" onClick={() => startEdit(event)}>
                    <Pencil className="size-4" />
                  </Button>
                  <AlertDialog>
                    <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>
                      <Trash2 className="size-4 text-red-500" />
                    </AlertDialogTrigger>
                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>{t("clubEvents.delete")}</AlertDialogTitle>
                        <AlertDialogDescription>
                          {t("clubEvents.delete-confirm")}
                        </AlertDialogDescription>
                      </AlertDialogHeader>
                      <AlertDialogFooter>
                        <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                        <AlertDialogAction
                          onClick={() =>
                            remove.mutate({ params: { path: { clubId, eventId: event.id } } })
                          }
                        >
                          {t("clubEvents.delete")}
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>
                  {event.seriesId && (
                    <AlertDialog>
                      <AlertDialogTrigger
                        render={<Button variant="ghost" size="sm" className="text-red-500" />}
                      >
                        {t("clubEvents.delete-series")}
                      </AlertDialogTrigger>
                      <AlertDialogContent>
                        <AlertDialogHeader>
                          <AlertDialogTitle>{t("clubEvents.delete-series")}</AlertDialogTitle>
                          <AlertDialogDescription>
                            {t("clubEvents.delete-series-confirm")}
                          </AlertDialogDescription>
                        </AlertDialogHeader>
                        <AlertDialogFooter>
                          <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                          <AlertDialogAction
                            onClick={() =>
                              removeSeries.mutate({
                                params: { path: { clubId, eventId: event.id } },
                              })
                            }
                          >
                            {t("clubEvents.delete-series")}
                          </AlertDialogAction>
                        </AlertDialogFooter>
                      </AlertDialogContent>
                    </AlertDialog>
                  )}
                </div>
              )}
            </div>
          </CardHeader>
          <CardContent className="space-y-2">
            <p className="text-muted-foreground text-sm">
              {formatDateTime(event.startDate)}
              {event.endDate ? ` – ${formatDateTime(event.endDate)}` : ""}
              {event.location ? ` · ${event.location}` : ""}
            </p>
            {event.description ? (
              <p className="whitespace-pre-wrap text-sm">{event.description}</p>
            ) : null}
            <p className="flex items-center gap-2 text-xs">
              <span>
                {"✅"} {event.yesCount} {"·"} {"\u{1F914}"} {event.maybeCount} {"·"} {"❌"} {event.noCount} {"·"} {"❔"} {event.undecidedCount}
              </span>
              <ExpectedBadge clubId={clubId} eventId={event.id} />
            </p>
            {canManage && !showPast && !event.cancelled && lineupByEvent.has(event.id) && (
              <LineupCheck clubId={clubId} lineup={lineupByEvent.get(event.id)!} />
            )}
            <AttendanceToggle clubId={clubId} eventId={event.id} />
            <RehearsalPrepToggle clubId={clubId} eventId={event.id} canManage={canManage} />
            {canManage && <ClubSubstitutesPanel clubId={clubId} event={event} />}
            {canManage && !showPast && !event.cancelled && event.undecidedCount > 0 && (
              <RemindButton clubId={clubId} eventId={event.id} />
            )}
            {mayEdit && !event.cancelled && (
              <Button
                variant="outline"
                size="sm"
                disabled={cancel.isPending}
                onClick={() => cancel.mutate({ params: { path: { clubId, eventId: event.id } } })}
              >
                {t("clubEvents.cancel-event")}
              </Button>
            )}
            {mayEdit && event.cancelled && (
              <Button
                variant="outline"
                size="sm"
                disabled={reinstate.isPending}
                onClick={() => reinstate.mutate({ params: { path: { clubId, eventId: event.id } } })}
              >
                <Undo2 className="mr-1 size-4" />
                {t("clubEvents.reinstate")}
              </Button>
            )}
          </CardContent>
        </Card>
      ))}
    </div>
  )
}

type MatrixProps = { clubId: string; eventId: string }

/** Reminds every member without an answer; the server skips anyone reminded in the last 12 h. */
const RemindButton = ({ clubId, eventId }: MatrixProps) => {
  const { t } = useTranslation()
  const remind = $api.useMutation("post", "/v1/clubs/{clubId}/events/{eventId}/remind")
  return (
    <div className="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        disabled={remind.isPending}
        onClick={() => remind.mutate({ params: { path: { clubId, eventId } } })}
        data-testid="remind-open"
      >
        <BellRing className="mr-1 size-4" />
        {t("reminders.remindNow")}
      </Button>
      {remind.data && (
        <span className="text-xs text-muted-foreground" role="status">
          {remind.data.sent > 0 ? t("reminders.sent", { count: remind.data.sent }) : t("reminders.noneSent")}
        </span>
      )}
      {remind.isError && <span className="text-xs text-red-600">{t("reminders.failed")}</span>}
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
      <Button variant="ghost" size="sm" className="px-0" onClick={() => setOpen(true)}>
        <Users className="mr-1 size-4" />
        {t("clubEvents.showResponses")}
      </Button>
    )
  }
  return <AttendanceMatrix clubId={clubId} eventId={eventId} />
}

// "erwartet X/Y" — expected attendance inferred from RSVPs + absences. Uses the
// http shim since the availability endpoint isn't in the typed schema.
// ponytail: one request per event card (N+1); add a batch endpoint if the events
// list ever grows large enough to matter.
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
    <span className="bg-muted text-muted-foreground rounded px-1.5 py-0.5 text-xs">
      {t("clubEvents.expected")}: {data.expectedCount}/{data.totalCount}
    </span>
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
    <ul className="text-sm">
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
