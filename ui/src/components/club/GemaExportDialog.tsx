import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Download, Printer } from "lucide-react"
import { $api } from "@/src/api/client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { cn } from "@/src/lib/utils"
import { formatDateOnly } from "@/src/utils/DateFormat"
import {
  buildGemaCsv,
  buildGemaPrintHtml,
  countGaps,
  GEMA_EDITABLE_FIELDS,
  gemaFileName,
  printGemaHtml,
  type GemaColumns,
  type GemaEditableField,
  type GemaHeader,
  type GemaRow,
} from "@/src/utils/GemaExport"

type Props = { clubId: string; eventId: string; onClose: () => void }

type Edits = Record<string, Partial<Record<GemaEditableField, string>>>

/** Preview and export of an event's works. Edits live in this dialog only. */
export const GemaExportDialog = ({ clubId, eventId, onClose }: Props) => {
  const { t, i18n } = useTranslation()
  const [edits, setEdits] = useState<Edits>({})
  const [printBlocked, setPrintBlocked] = useState(false)

  // Never cached: program, scores and notes may have changed since last time.
  const { data, isPending, isError } = $api.useQuery(
    "get",
    "/v1/clubs/{clubId}/events/{eventId}/program/gema",
    { params: { path: { clubId, eventId } } },
    { gcTime: 0, staleTime: Infinity },
  )

  const rows = (data?.works ?? []).map((work) => ({
    id: work.entryId,
    position: work.position,
    title: work.title,
    composer: work.composer ?? "",
    arranger: work.arranger ?? "",
    duration: work.durationMinutes?.toString() ?? "",
    ...edits[work.entryId],
  }))
  const gaps = countGaps(rows)

  const columns: GemaColumns = [
    t("gema.position"),
    t("gema.work"),
    t("gema.composer"),
    t("gema.arranger"),
    t("gema.duration"),
  ]
  const header: GemaHeader = data
    ? [
        [t("gema.club"), data.clubName],
        [t("gema.event"), data.eventName],
        [t("gema.date"), formatDateOnly(data.date, i18n.language)],
        [t("gema.location"), data.location],
      ]
    : []

  const edit = (id: string, field: GemaEditableField, value: string) =>
    setEdits((all) => ({ ...all, [id]: { ...all[id], [field]: value } }))

  const exportCsv = () => {
    if (!data) return
    const blob = new Blob([buildGemaCsv(header, columns, rows)], { type: "text/csv;charset=utf-8" })
    const url = URL.createObjectURL(blob)
    const link = document.createElement("a")
    link.href = url
    link.download = gemaFileName(t("gema.listTitle"), data.eventName, data.date)
    link.click()
    URL.revokeObjectURL(url)
  }

  const print = () =>
    setPrintBlocked(
      !printGemaHtml(buildGemaPrintHtml(t("gema.listTitle"), i18n.language, header, columns, rows)),
    )

  const fieldInput = (row: GemaRow & { id: string }, field: GemaEditableField) => {
    const missing = row[field].trim() === ""
    return (
      <Input
        value={row[field]}
        placeholder={t("gema.missing")}
        aria-label={`${t(`gema.${field}`)}: ${row.title}`}
        data-missing={missing}
        data-testid={`gema-${field}`}
        className={cn(missing && "border-amber-500 bg-amber-500/10")}
        onChange={(e) => edit(row.id, field, e.target.value)}
      />
    )
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-3xl" data-testid="gema-dialog">
        <DialogHeader>
          <DialogTitle className="pr-8">{t("gema.title")}</DialogTitle>
          <DialogDescription>{t("gema.description")}</DialogDescription>
        </DialogHeader>

        {isPending && <p className="text-muted-foreground">{t("gema.loading")}</p>}
        {isError && <p className="text-destructive">{t("gema.error")}</p>}
        {data && rows.length === 0 && <p data-testid="gema-empty">{t("gema.empty")}</p>}

        {rows.length > 0 && (
          <>
            <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1">
              {header.map(([label, value]) => (
                <div key={label} className="contents">
                  <dt className="text-muted-foreground">{label}</dt>
                  <dd className="break-words">{value || "–"}</dd>
                </div>
              ))}
            </dl>

            {/* A table on wide screens, stacked rows on phones. */}
            <table className="block w-full sm:table">
              <thead className="hidden sm:table-header-group">
                <tr className="text-muted-foreground text-left">
                  {columns.map((column) => (
                    <th key={column} className="px-1 pb-2 font-medium">
                      {column}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="block space-y-3 sm:table-row-group">
                {rows.map((row) => (
                  <tr
                    key={row.id}
                    className="grid grid-cols-[1.5rem_1fr] gap-x-1 gap-y-2 rounded-lg border p-3 sm:table-row"
                    data-testid="gema-row"
                  >
                    <td className="text-muted-foreground sm:px-1">{row.position}.</td>
                    <td className="font-medium break-words sm:px-1">{row.title}</td>
                    {GEMA_EDITABLE_FIELDS.map((field) => (
                      <td
                        key={field}
                        className={cn("col-span-2 sm:p-1", field === "duration" && "sm:w-28")}
                      >
                        <span className="text-muted-foreground mb-1 block text-xs sm:hidden">
                          {t(`gema.${field}`)}
                        </span>
                        {fieldInput(row, field)}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>

            <div className="text-muted-foreground space-y-1">
              {gaps > 0 && (
                <p className="text-foreground" data-testid="gema-gaps">
                  {t("gema.gaps", { count: gaps })}
                </p>
              )}
              <p>{t("gema.names")}</p>
              <p>{t("gema.localOnly")}</p>
            </div>
            {printBlocked && <p className="text-destructive">{t("gema.printBlocked")}</p>}

            <DialogFooter>
              <Button variant="outline" onClick={print} data-testid="gema-print">
                <Printer className="size-4" />
                {t("gema.print")}
              </Button>
              <Button onClick={exportCsv} data-testid="gema-csv">
                <Download className="size-4" />
                {t("gema.csv")}
              </Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
