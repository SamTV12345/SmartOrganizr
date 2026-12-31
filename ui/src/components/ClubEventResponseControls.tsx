import { useState } from "react"
import { useTranslation } from "react-i18next"
import { $api } from "@/src/api/client"
import { useQueryClient } from "@tanstack/react-query"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { cn } from "@/src/lib/utils"
import type { ClubEventModel, ClubEventResponseStatus } from "@/src/models/ClubEvent"

type Answer = Exclude<ClubEventResponseStatus, "">
type Props = {
  event: ClubEventModel
  /** "hero" sits on the coloured panel of the start page. */
  tone?: "default" | "hero"
}

const STATUSES: { value: Answer; labelKey: string }[] = [
  { value: "YES", labelKey: "clubEvents.respondYes" },
  { value: "MAYBE", labelKey: "clubEvents.respondMaybe" },
  { value: "NO", labelKey: "clubEvents.respondNo" },
]

export const ClubEventResponseControls = ({ event, tone = "default" }: Props) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [reason, setReason] = useState(event.myReason ?? "")
  const hero = tone === "hero"

  const mutation = $api.useMutation("put", "/v1/clubs/{clubId}/events/{eventId}/response", {
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["get", "/v1/club-events"] })
      queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events"] })
      queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/lineup"] })
      queryClient.invalidateQueries({ queryKey: ["get", "/v1/clubs/{clubId}/events/{eventId}/attendance"] })
      queryClient.invalidateQueries({ queryKey: ["club-availability", event.clubId] })
    },
  })

  const submit = (status: Answer) => {
    // The reason belongs to a "no" or "maybe"; its field is hidden after a "yes".
    const given = status === "YES" ? "" : reason.trim()
    if (status === "YES") setReason("")
    mutation.mutate({
      params: { path: { clubId: event.clubId, eventId: event.id } },
      body: { status, reason: given || undefined },
    })
  }

  const submitReason = () => {
    if (event.myStatus && reason !== (event.myReason ?? "")) submit(event.myStatus)
  }

  // The server rejects responses to cancelled events; don't offer the buttons.
  if (event.cancelled) {
    return <p className="text-sm text-destructive">{t("clubEvents.cancelled")}</p>
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2" role="group" aria-label={t("home.answerGroup", { event: event.summary })}>
        {STATUSES.map(({ value, labelKey }) => (
          <AnswerButton
            key={value}
            label={t(labelKey)}
            chosen={event.myStatus === value}
            // Before an answer, "yes" leads; afterwards only the given answer stands out.
            leading={hero && !event.myStatus && value === "YES"}
            hero={hero}
            disabled={mutation.isPending}
            onClick={() => submit(value)}
          />
        ))}
      </div>
      {/* A reason only matters once the answer is not a plain yes. */}
      {(event.myStatus === "NO" || event.myStatus === "MAYBE") && (
        <Input
          placeholder={t("clubEvents.reasonPlaceholder")}
          aria-label={t("clubEvents.reasonPlaceholder")}
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          onBlur={submitReason}
          className={cn(hero && "border-white/50 bg-white/10 text-white placeholder:text-hero-muted")}
        />
      )}
      {mutation.isError && (
        <p role="alert" className={cn("text-sm", hero ? "text-brass-soft" : "text-destructive")}>
          {t("clubEvents.respondFailed")}
        </p>
      )}
    </div>
  )
}

type AnswerButtonProps = {
  label: string
  chosen: boolean
  leading: boolean
  hero: boolean
  disabled: boolean
  onClick: () => void
}

const AnswerButton = ({ label, chosen, leading, hero, disabled, onClick }: AnswerButtonProps) => {
  const strong = chosen || leading
  return (
    <Button
      variant={strong ? "default" : "outline"}
      size={hero ? "lg" : "default"}
      aria-pressed={chosen}
      disabled={disabled}
      onClick={onClick}
      className={cn(
        hero && "flex-1 px-4 sm:flex-none",
        hero && strong && "bg-white text-[#0a3445] hover:bg-white/90",
        hero && !strong && "border-white/50 bg-transparent text-white hover:bg-white/10 hover:text-white dark:bg-transparent",
      )}
    >
      {label}
    </Button>
  )
}
