import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { useTranslation } from "react-i18next"
import { useQueryClient } from "@tanstack/react-query"
import { ChevronDown, ChevronUp, FileMusic, NotebookPen, Pencil, Play, Plus, Trash2 } from "lucide-react"
import { $api } from "@/src/api/client"
import type { RehearsalHint } from "@/src/api/types"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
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
import { downloadPdfBlob, pdfKey } from "@/src/player/notePdf"
import { buildPieceOptions, formatBars, movedIds, parseBars, pieceKey, visibleHints } from "@/src/utils/RehearsalPrep"

type Props = { clubId: string; eventId: string; canManage?: boolean }

const HINTS_PATH = "/v1/clubs/{clubId}/events/{eventId}/rehearsal-hints"

/** Loads on click, like the response matrix: one request per event card would add up. */
export const RehearsalPrepToggle = (props: Props) => {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  return (
    <div className="space-y-2">
      <Button
        variant="ghost"
        className="-ml-2 px-2"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        data-testid="rehearsal-prep-toggle"
      >
        <NotebookPen className="mr-1 size-4" />
        {t("rehearsalPrep.title")}
        {open ? <ChevronUp className="size-4" /> : <ChevronDown className="size-4" />}
      </Button>
      {open && <RehearsalPrepSection {...props} />}
    </div>
  )
}

const RehearsalPrepSection = ({ clubId, eventId, canManage = false }: Props) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  // The leadership edits the whole list; members start with what concerns them.
  const [showAll, setShowAll] = useState(canManage)
  const [editing, setEditing] = useState<string>() // hint id or "new"
  const path = { clubId, eventId }

  const { data, isLoading, isError } = $api.useQuery("get", HINTS_PATH, { params: { path } })
  const hints = data ?? []
  const shown = visibleHints(hints, showAll)
  const hasOthers = hints.some((h) => !h.forMe)

  const refresh = () => queryClient.invalidateQueries({ queryKey: ["get", HINTS_PATH, { params: { path } }] })
  const reorder = $api.useMutation("put", `${HINTS_PATH}/order`, { onSettled: refresh })
  const remove = $api.useMutation("delete", `${HINTS_PATH}/{hintId}`, { onSettled: refresh })
  const practice = $api.useMutation("put", `${HINTS_PATH}/{hintId}/practiced`, { onSettled: refresh })
  const failed = reorder.isError || remove.isError || practice.isError

  if (isLoading) return null
  if (isError) return <p className="text-sm text-destructive">{t("rehearsalPrep.loadFailed")}</p>

  return (
    <div className="space-y-3 rounded-lg border p-3" data-testid="rehearsal-prep">
      {hasOthers && (
        <div className="flex flex-wrap gap-2">
          <Button size="sm" variant={showAll ? "outline" : "default"} aria-pressed={!showAll} onClick={() => setShowAll(false)}>
            {t("rehearsalPrep.mine")}
          </Button>
          <Button size="sm" variant={showAll ? "default" : "outline"} aria-pressed={showAll} onClick={() => setShowAll(true)}>
            {t("rehearsalPrep.all")}
          </Button>
        </div>
      )}

      {shown.length === 0 && (
        <p className="text-muted-foreground text-sm">{t(hints.length === 0 ? "rehearsalPrep.empty" : "rehearsalPrep.emptyMine")}</p>
      )}

      {shown.length > 0 && (
        <ul className="space-y-2">
          {shown.map((hint) =>
            editing === hint.id ? (
              <li key={hint.id}>
                <HintForm clubId={clubId} eventId={eventId} hint={hint} onDone={() => setEditing(undefined)} />
              </li>
            ) : (
              <li
                key={hint.id}
                className={`flex items-start gap-3 rounded-lg border p-3 ${hint.sectionId && hint.forMe ? "border-accentDark" : ""}`}
                data-testid="rehearsal-hint"
              >
                <Checkbox
                  className="mt-1"
                  checked={hint.practiced}
                  disabled={practice.isPending}
                  aria-label={t("rehearsalPrep.practiced", { title: hint.title })}
                  onCheckedChange={(checked) =>
                    practice.mutate({ params: { path: { ...path, hintId: hint.id } }, body: { practiced: checked === true } })
                  }
                />
                <div className="min-w-0 flex-1 space-y-1">
                  <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                    <span className={`min-w-0 break-words font-medium ${hint.practiced ? "text-muted-foreground line-through" : ""}`}>
                      {hint.title}
                    </span>
                    {hint.barFrom != null && (
                      <span className="text-muted-foreground">
                        {t("rehearsalPrep.bars", { bars: formatBars(hint.barFrom, hint.barTo) })}
                      </span>
                    )}
                    {hint.sectionName && (
                      <span
                        className={`rounded px-1.5 py-0.5 text-xs ${hint.forMe ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground"}`}
                      >
                        {hint.sectionName}
                      </span>
                    )}
                  </p>
                  {hint.text && <p className="whitespace-pre-wrap wrap-anywhere text-sm">{hint.text}</p>}
                  <div className="flex flex-wrap items-center gap-1">
                    <OpenSheetMusic clubId={clubId} eventId={eventId} hint={hint} />
                    {canManage && (
                      <>
                        {showAll && hints.length > 1 && (
                          <>
                            {([-1, 1] as const).map((dir) => {
                              const index = hints.indexOf(hint)
                              const Icon = dir === -1 ? ChevronUp : ChevronDown
                              return (
                                <Button
                                  key={dir}
                                  variant="ghost"
                                  size="sm"
                                  className="px-2"
                                  aria-label={t(dir === -1 ? "rehearsalPrep.up" : "rehearsalPrep.down")}
                                  disabled={reorder.isPending || index + dir < 0 || index + dir >= hints.length}
                                  onClick={() => reorder.mutate({ params: { path }, body: { ids: movedIds(hints, index, dir) } })}
                                >
                                  <Icon className="size-4" />
                                </Button>
                              )
                            })}
                          </>
                        )}
                        <Button variant="ghost" size="sm" className="px-2" aria-label={t("rehearsalPrep.edit")} onClick={() => setEditing(hint.id)}>
                          <Pencil className="size-4" />
                        </Button>
                        <AlertDialog>
                          <AlertDialogTrigger render={<Button variant="ghost" size="sm" className="px-2" aria-label={t("rehearsalPrep.delete")} />}>
                            <Trash2 className="size-4 text-destructive" />
                          </AlertDialogTrigger>
                          <AlertDialogContent>
                            <AlertDialogHeader>
                              <AlertDialogTitle>{t("rehearsalPrep.delete")}</AlertDialogTitle>
                              <AlertDialogDescription>{t("rehearsalPrep.deleteConfirm")}</AlertDialogDescription>
                            </AlertDialogHeader>
                            <AlertDialogFooter>
                              <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                              <AlertDialogAction onClick={() => remove.mutate({ params: { path: { ...path, hintId: hint.id } } })}>
                                {t("rehearsalPrep.delete")}
                              </AlertDialogAction>
                            </AlertDialogFooter>
                          </AlertDialogContent>
                        </AlertDialog>
                      </>
                    )}
                  </div>
                </div>
              </li>
            ),
          )}
        </ul>
      )}

      {failed && <p className="text-sm text-destructive" role="alert">{t("rehearsalPrep.saveFailed")}</p>}
      {hints.length > 0 && <p className="text-muted-foreground text-xs">{t("rehearsalPrep.private")}</p>}

      {canManage &&
        (editing === "new" ? (
          <HintForm clubId={clubId} eventId={eventId} onDone={() => setEditing(undefined)} />
        ) : (
          <Button variant="outline" size="sm" onClick={() => setEditing("new")} data-testid="rehearsal-hint-add">
            <Plus className="size-4" />
            {t("rehearsalPrep.add")}
          </Button>
        ))}
    </div>
  )
}

/** Play mode at the piece, else the member's archive part, else no button at all. */
const OpenSheetMusic = ({ clubId, eventId, hint }: { clubId: string; eventId: string; hint: RehearsalHint }) => {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [failed, setFailed] = useState(false)
  const { scoreId, partId, playStart } = hint

  if (playStart) {
    return (
      <Button variant="outline" size="sm" onClick={() => navigate(`/play/event/${clubId}/${eventId}?start=${playStart}`)}>
        <Play className="size-4" />
        {t("rehearsalPrep.open")}
      </Button>
    )
  }
  if (!scoreId || !partId) return null

  const openPart = async () => {
    setFailed(false)
    // Opened synchronously so popup blockers allow it; filled once the PDF is there.
    const win = window.open("", "_blank")
    try {
      const url = URL.createObjectURL(await downloadPdfBlob(pdfKey({ kind: "part", clubId, scoreId, partId })))
      if (win) win.location.href = url
      else window.location.href = url
    } catch {
      win?.close()
      setFailed(true)
    }
  }
  return (
    <>
      <Button variant="outline" size="sm" onClick={() => void openPart()}>
        <FileMusic className="size-4" />
        {t("rehearsalPrep.open")}
      </Button>
      {failed && <span className="text-xs text-destructive">{t("rehearsalPrep.openFailed")}</span>}
    </>
  )
}

const selectClass = "border-input bg-background h-9 w-full min-w-0 rounded-md border px-2 text-sm"

const HintForm = ({ clubId, eventId, hint, onDone }: { clubId: string; eventId: string; hint?: RehearsalHint; onDone: () => void }) => {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [title, setTitle] = useState(hint?.title ?? "")
  const [scoreId, setScoreId] = useState(hint?.scoreId ?? undefined)
  // Free titles are typed; picked pieces take the title from the list.
  const [freeTitle, setFreeTitle] = useState(!hint?.scoreId)
  const [sectionId, setSectionId] = useState(hint?.sectionId ?? "")
  const [barFrom, setBarFrom] = useState(hint?.barFrom?.toString() ?? "")
  const [barTo, setBarTo] = useState(hint?.barTo?.toString() ?? "")
  const [text, setText] = useState(hint?.text ?? "")

  const path = { clubId, eventId }
  const { data: program } = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/program", { params: { path } })
  const { data: scores } = $api.useQuery("get", "/v1/clubs/{clubId}/scores", { params: { path: { clubId } } })
  const { data: sections } = $api.useQuery("get", "/v1/clubs/{clubId}/sections", { params: { path: { clubId } } })
  const options = buildPieceOptions(program ?? [], scores ?? [])
  const all = [...options.program, ...options.archive]
  const selected = freeTitle ? "" : pieceKey({ title, scoreId })

  const mutation = {
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["get", HINTS_PATH, { params: { path } }] })
      onDone()
    },
  }
  const create = $api.useMutation("post", HINTS_PATH, mutation)
  const update = $api.useMutation("put", `${HINTS_PATH}/{hintId}`, mutation)
  const pending = create.isPending || update.isPending
  const bars = parseBars(barFrom, barTo)

  const pick = (key: string) => {
    const option = all.find((o) => o.key === key)
    setFreeTitle(!option)
    setTitle(option?.title ?? "")
    setScoreId(option?.scoreId)
  }

  const submit = () => {
    if (!title.trim() || !bars || pending) return
    const body = { title, scoreId, sectionId: sectionId || undefined, barFrom: bars.from, barTo: bars.to, text }
    if (hint) update.mutate({ params: { path: { ...path, hintId: hint.id } }, body })
    else create.mutate({ params: { path }, body })
  }

  const id = `hint-${eventId}-${hint?.id ?? "new"}`
  return (
    <form
      className="bg-muted/30 space-y-3 rounded-lg border p-3"
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
      data-testid="rehearsal-hint-form"
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="grid min-w-0 content-start gap-2">
          <Label htmlFor={`${id}-piece`}>{t("rehearsalPrep.piece")}</Label>
          <select id={`${id}-piece`} className={selectClass} value={selected} onChange={(e) => pick(e.target.value)}>
            <option value="">{t("rehearsalPrep.freeTitle")}</option>
            {/* Keeps an existing link selectable while the lists load. */}
            {selected && !all.some((o) => o.key === selected) && <option value={selected}>{title}</option>}
            {(["program", "archive"] as const).map(
              (group) =>
                options[group].length > 0 && (
                  <optgroup key={group} label={t(`rehearsalPrep.${group}`)}>
                    {options[group].map((o) => (
                      <option key={o.key} value={o.key}>
                        {o.title}
                      </option>
                    ))}
                  </optgroup>
                ),
            )}
          </select>
          {freeTitle && (
            <Input
              value={title}
              maxLength={255}
              placeholder={t("rehearsalPrep.titlePlaceholder")}
              aria-label={t("rehearsalPrep.titlePlaceholder")}
              onChange={(e) => setTitle(e.target.value)}
            />
          )}
        </div>
        <div className="grid min-w-0 content-start gap-2">
          <Label htmlFor={`${id}-section`}>{t("rehearsalPrep.section")}</Label>
          <select id={`${id}-section`} className={selectClass} value={sectionId} onChange={(e) => setSectionId(e.target.value)}>
            <option value="">{t("rehearsalPrep.everyone")}</option>
            {(sections ?? []).map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-3 sm:max-w-64">
        <div className="grid gap-2">
          <Label htmlFor={`${id}-from`}>{t("rehearsalPrep.barFrom")}</Label>
          <Input id={`${id}-from`} type="number" min={1} max={9999} value={barFrom} onChange={(e) => setBarFrom(e.target.value)} />
        </div>
        <div className="grid gap-2">
          <Label htmlFor={`${id}-to`}>{t("rehearsalPrep.barTo")}</Label>
          <Input id={`${id}-to`} type="number" min={1} max={9999} value={barTo} onChange={(e) => setBarTo(e.target.value)} />
        </div>
      </div>
      {!bars && <p className="text-sm text-destructive">{t("rehearsalPrep.barsInvalid")}</p>}
      <div className="grid gap-2">
        <Label htmlFor={`${id}-text`}>{t("rehearsalPrep.text")}</Label>
        <Textarea
          id={`${id}-text`}
          value={text}
          maxLength={1000}
          placeholder={t("rehearsalPrep.textPlaceholder")}
          onChange={(e) => setText(e.target.value)}
        />
      </div>
      {(create.isError || update.isError) && <p className="text-sm text-destructive" role="alert">{t("rehearsalPrep.saveFailed")}</p>}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" size="sm" disabled={!title.trim() || !bars || pending}>
          {t("rehearsalPrep.save")}
        </Button>
        <Button type="button" variant="outline" size="sm" onClick={onDone}>
          {t("cancel")}
        </Button>
      </div>
    </form>
  )
}
