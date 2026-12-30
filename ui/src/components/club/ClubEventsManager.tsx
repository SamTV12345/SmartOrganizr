import { useState } from "react"
import { $api } from "@/src/api/client"
import { useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { format } from "date-fns"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Label } from "@/components/ui/label"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Plus } from "lucide-react"
import type { ClubEventModel } from "@/src/models/ClubEvent"
import type { ClubSection } from "@/src/api/types"
import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import { useQuery } from "@tanstack/react-query"
import { ClubEventCard } from "@/src/components/club/ClubEventCard"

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
  const [formOpen, setFormOpen] = useState(false)
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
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
    setFormOpen(false)
    create.reset()
    update.reset()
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

  const startEdit = (event: ClubEventModel) => {
    setFormOpen(true)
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

  // The next event is open from the start; everything else on demand.
  const isOpen = (event: ClubEventModel) => expanded[event.id] ?? (!showPast && event.id === events[0]?.id)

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
          <Button onClick={() => setFormOpen(true)}>
            <Plus /> {t("clubEvents.create")}
          </Button>
        )}
      </div>

      <Dialog
        open={formOpen}
        onOpenChange={(open) => {
          if (open) setFormOpen(true)
          else resetForm()
        }}
      >
        <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>{editingId ? t("clubEvents.edit") : t("clubEvents.create")}</DialogTitle>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (canSubmit) onSubmit()
            }}
          >
            {editingId && events.some((e) => e.id === editingId && e.seriesId) && (
              <p className="bg-muted text-muted-foreground rounded-lg p-3 text-sm">{t("clubEvents.seriesEditHint")}</p>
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
                  items={EVENT_TYPES.map((type) => ({ value: type, label: t(`clubEvents.type.${type}`) }))}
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
                    items={[
                      { value: "__all__", label: t("clubEvents.wholeClub") },
                      ...sections.map((section) => ({ value: section.id ?? "", label: section.name })),
                    ]}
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
                    items={REPEAT_FREQUENCIES.map((frequency) => ({
                      value: frequency,
                      label: t(`clubEvents.repeat.${frequency}`),
                    }))}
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
            {(create.isError || update.isError) && (
              <p role="alert" className="text-destructive text-sm">
                {t("clubEvents.saveFailed")}
              </p>
            )}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={resetForm}>
                {t("cancel")}
              </Button>
              <Button type="submit" disabled={!canSubmit}>
                {t("save")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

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
          onEdit={() => startEdit(event)}
          onChanged={invalidate}
        />
      ))}
    </div>
  )
}
