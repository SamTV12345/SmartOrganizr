import { useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import { $api } from "@/src/api/client"
import type { ClubSection } from "@/src/api/types"
import { Input } from "@/components/ui/input"
import { parseMinLineup } from "@/src/utils/Lineup"

type Props = { clubId: string; section: ClubSection; onSaved: () => void }

/** Minimum lineup of one section, saved on blur or Enter; empty turns the check off. */
export const SectionMinLineup = ({ clubId, section, onSaved }: Props) => {
  const { t } = useTranslation()
  // null until the user types. From then on a reload of the list must not touch the input.
  const [draft, setDraft] = useState<string | null>(null)
  const value = draft ?? String(section.minLineup ?? "")
  // The value sent last; undefined after a failure, so it can be sent again. `section`
  // lags behind until the list is reloaded, a quick second change would look like none.
  const sent = useRef<number | null | undefined>(section.minLineup ?? null)
  const save = $api.useMutation("put", "/v1/clubs/{clubId}/sections/{sectionId}/min-lineup", {
    // One at a time per section, so an older value cannot overtake a newer one.
    scope: { id: `min-lineup-${section.id}` },
    onSuccess: onSaved,
    onError: (_, { body }) => {
      if (sent.current === (body.minLineup ?? null)) sent.current = undefined
    },
  })
  const parsed = parseMinLineup(value)

  const commit = () => {
    if (draft === null || parsed === undefined || parsed === sent.current) return
    sent.current = parsed
    save.mutate({
      params: { path: { clubId, sectionId: section.id ?? "" } },
      body: { minLineup: parsed ?? undefined },
    })
  }

  return (
    <>
      <label className="text-muted-foreground order-last flex w-full items-center gap-2 text-xs sm:order-none sm:w-auto">
        {t("lineup.minLabel")}
        <Input
          type="text"
          inputMode="numeric"
          className="w-14 text-center"
          placeholder="–"
          value={value}
          aria-label={t("lineup.minFor", { section: section.name })}
          aria-invalid={parsed === undefined || save.isError}
          onChange={(e) => {
            if (draft === null) sent.current = section.minLineup ?? null
            setDraft(e.target.value)
          }}
          onBlur={commit}
          onKeyDown={(e) => {
            if (e.key === "Enter") e.currentTarget.blur()
          }}
        />
      </label>
      {(parsed === undefined || save.isError) && (
        <p className="order-last w-full text-xs text-destructive" role="alert">
          {t(parsed === undefined ? "lineup.minInvalid" : "lineup.saveFailed")}
        </p>
      )}
    </>
  )
}
