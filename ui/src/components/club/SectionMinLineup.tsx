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
  const [value, setValue] = useState(section.minLineup ? String(section.minLineup) : "")
  // Compared with what was saved last, not with `section`: that one lags behind until
  // the list is reloaded, and a quick second change would look like no change.
  const saved = useRef<number | null>(section.minLineup ?? null)
  const save = $api.useMutation("put", "/v1/clubs/{clubId}/sections/{sectionId}/min-lineup", {
    onSuccess: (_, { body }) => {
      saved.current = body.minLineup ?? null
      onSaved()
    },
  })
  const parsed = parseMinLineup(value)

  const commit = () => {
    if (parsed === undefined || parsed === saved.current) return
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
          disabled={save.isPending}
          aria-label={t("lineup.minFor", { section: section.name })}
          aria-invalid={parsed === undefined || save.isError}
          onChange={(e) => setValue(e.target.value)}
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
