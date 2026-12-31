import { useId, useState, type ReactNode } from "react"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import { format } from "date-fns"
import { $api, http as axios } from "@/src/api/client"
import type { ClubSection } from "@/src/api/types"
import { apiURL } from "@/src/Keycloak"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import type { ClubEventModel } from "@/src/models/ClubEvent"

const EVENT_TYPES = ["REHEARSAL", "CONCERT", "OTHER"] as const
type EventType = (typeof EVENT_TYPES)[number]

const REPEAT_FREQUENCIES = ["NONE", "WEEKLY", "BIWEEKLY", "MONTHLY"] as const
type RepeatFrequency = (typeof REPEAT_FREQUENCIES)[number]

const WHOLE_CLUB = "__all__"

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

const emptyForm = (sectionId: string): FormState => ({
  summary: "",
  eventType: "REHEARSAL",
  startDate: "",
  endDate: "",
  location: "",
  description: "",
  sectionId,
  repeatFrequency: "NONE",
  repeatUntil: "",
})

const toLocalInput = (iso: string) => {
  try {
    return format(new Date(iso), "yyyy-MM-dd'T'HH:mm")
  } catch {
    return ""
  }
}

// Series editing is out of scope: edits always target the single occurrence.
const formOf = (event: ClubEventModel): FormState => ({
  ...emptyForm(event.sectionId ?? ""),
  summary: event.summary,
  eventType: event.eventType,
  startDate: toLocalInput(event.startDate),
  endDate: event.endDate ? toLocalInput(event.endDate) : "",
  location: event.location ?? "",
  description: event.description ?? "",
})

const isComplete = (form: FormState) =>
  form.summary.trim() !== "" &&
  form.startDate !== "" &&
  (form.repeatFrequency === "NONE" || form.repeatUntil !== "")

const toBody = (form: FormState) => ({
  summary: form.summary,
  eventType: form.eventType,
  startDate: new Date(form.startDate).toISOString(),
  endDate: form.endDate ? new Date(form.endDate).toISOString() : undefined,
  location: form.location.trim() || undefined,
  description: form.description.trim() || undefined,
  sectionId: form.sectionId || undefined,
  repeat:
    form.repeatFrequency === "NONE"
      ? undefined
      : {
          frequency: form.repeatFrequency,
          // End of the chosen day so the last matching occurrence is included.
          until: new Date(`${form.repeatUntil}T23:59:59`).toISOString(),
        },
})

type Props = {
  clubId: string
  /** The event to edit; without one the dialog creates a new event. */
  event?: ClubEventModel
  /** Set for a Registerführer, who may only target their own section. */
  boundSectionId?: string
  onClose: () => void
  onSaved: () => void
}

/** Mounted while open, so every opening starts from a fresh form. */
export const ClubEventFormDialog = ({ clubId, event, boundSectionId, onClose, onSaved }: Props) => {
  const { t } = useTranslation()
  const [form, setForm] = useState(() => (event ? formOf(event) : emptyForm(boundSectionId ?? "")))
  const set = <K extends keyof FormState>(key: K, value: FormState[K]) => setForm((f) => ({ ...f, [key]: value }))

  const options = {
    onSuccess: () => {
      onSaved()
      onClose()
    },
  }
  const create = $api.useMutation("post", "/v1/clubs/{clubId}/events", options)
  const update = $api.useMutation("put", "/v1/clubs/{clubId}/events/{eventId}", options)
  const canSubmit = isComplete(form) && !create.isPending && !update.isPending

  const save = () => {
    if (!canSubmit) return
    if (event) {
      update.mutate({ params: { path: { clubId, eventId: event.id } }, body: toBody(form) })
    } else {
      create.mutate({ params: { path: { clubId } }, body: toBody(form) })
    }
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{t(event ? "clubEvents.edit" : "clubEvents.create")}</DialogTitle>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            save()
          }}
        >
          {event?.seriesId && (
            <p className="bg-muted text-muted-foreground rounded-lg p-3 text-sm">{t("clubEvents.seriesEditHint")}</p>
          )}
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label={t("clubEvents.field.summary")}>
              {(id) => <Input id={id} value={form.summary} onChange={(e) => set("summary", e.target.value)} />}
            </Field>
            <Choice
              label={t("clubEvents.field.type")}
              value={form.eventType}
              options={EVENT_TYPES.map((type) => ({ value: type, label: t(`clubEvents.type.${type}`) }))}
              onChange={(value) => set("eventType", value as EventType)}
            />
            <SectionChoice
              clubId={clubId}
              boundSectionId={boundSectionId}
              value={form.sectionId}
              onChange={(value) => set("sectionId", value)}
            />
            <Field label={t("clubEvents.field.start")}>
              {(id) => (
                <Input id={id} type="datetime-local" value={form.startDate} onChange={(e) => set("startDate", e.target.value)} />
              )}
            </Field>
            <Field label={t("clubEvents.field.end")}>
              {(id) => (
                <Input id={id} type="datetime-local" value={form.endDate} onChange={(e) => set("endDate", e.target.value)} />
              )}
            </Field>
            {!event && (
              <Choice
                label={t("clubEvents.repeat.label")}
                value={form.repeatFrequency}
                options={REPEAT_FREQUENCIES.map((value) => ({ value, label: t(`clubEvents.repeat.${value}`) }))}
                onChange={(value) => set("repeatFrequency", value as RepeatFrequency)}
              />
            )}
            {form.repeatFrequency !== "NONE" && (
              <Field label={t("clubEvents.repeat.until")}>
                {(id) => (
                  <Input id={id} type="date" value={form.repeatUntil} onChange={(e) => set("repeatUntil", e.target.value)} />
                )}
              </Field>
            )}
          </div>
          <Field label={t("clubEvents.field.location")}>
            {(id) => <Input id={id} value={form.location} onChange={(e) => set("location", e.target.value)} />}
          </Field>
          <Field label={t("clubEvents.field.description")}>
            {(id) => (
              <Textarea id={id} rows={3} value={form.description} onChange={(e) => set("description", e.target.value)} />
            )}
          </Field>
          {(create.isError || update.isError) && (
            <p role="alert" className="text-destructive text-sm">
              {t("clubEvents.saveFailed")}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              {t("cancel")}
            </Button>
            <Button type="submit" disabled={!canSubmit}>
              {t("save")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

const Field = ({ label, children }: { label: string; children: (id: string) => ReactNode }) => {
  const id = useId()
  return (
    <div className="grid content-start gap-2">
      <Label htmlFor={id}>{label}</Label>
      {children(id)}
    </div>
  )
}

type ChoiceProps = {
  label: string
  value: string
  options: { value: string; label: string }[]
  disabled?: boolean
  hint?: string
  onChange: (value: string) => void
}

const Choice = ({ label, value, options, disabled, hint, onChange }: ChoiceProps) => (
  <Field label={label}>
    {(id) => (
      <>
        <Select value={value} items={options} disabled={disabled} onValueChange={(next) => next && onChange(next)}>
          <SelectTrigger id={id} className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {options.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {hint && <p className="text-muted-foreground text-sm">{hint}</p>}
      </>
    )}
  </Field>
)

type SectionChoiceProps = {
  clubId: string
  boundSectionId?: string
  value: string
  onChange: (sectionId: string) => void
}

const SectionChoice = ({ clubId, boundSectionId, value, onChange }: SectionChoiceProps) => {
  const { t } = useTranslation()
  const { data: sections = [] } = useQuery<ClubSection[]>({
    queryKey: ["club-sections", clubId],
    queryFn: async () => (await axios.get<ClubSection[]>(`${apiURL}/v1/clubs/${clubId}/sections`)).data,
  })
  if (sections.length === 0) return null

  const bound = boundSectionId !== undefined
  const options = sections
    .filter((section) => !bound || section.id === boundSectionId)
    .map((section) => ({ value: section.id ?? "", label: section.name ?? "" }))
  // A Registerführer has no club-wide option: those events concern members they do not lead.
  if (!bound) options.unshift({ value: WHOLE_CLUB, label: t("clubEvents.wholeClub") })

  return (
    <Choice
      label={t("clubEvents.field.section")}
      value={value || WHOLE_CLUB}
      options={options}
      disabled={bound}
      hint={bound ? t("clubEvents.sectionBoundHint") : undefined}
      onChange={(next) => onChange(next === WHOLE_CLUB ? "" : next)}
    />
  )
}
