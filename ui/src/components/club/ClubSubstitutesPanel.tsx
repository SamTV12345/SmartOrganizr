import { useState } from "react"
import { useTranslation } from "react-i18next"
import { useQueryClient } from "@tanstack/react-query"
import { Copy, Link2, Mail, Trash2, UserPlus, X } from "lucide-react"
import { $api } from "@/src/api/client"
import type { components } from "@/src/api/schema"
import type { ClubEventModel } from "@/src/models/ClubEvent"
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
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/src/lib/utils"
import { canRequestSubstitute } from "@/src/utils/Substitutes"

type SubstituteRequest = components["schemas"]["dto.SubstituteRequestDto"]
type SubstituteLink = components["schemas"]["dto.SubstituteLinkDto"]
type Props = { clubId: string; event: ClubEventModel }

const LIST_PATH = "/v1/clubs/{clubId}/events/{eventId}/substitutes" as const

const STATUS_STYLE: Record<SubstituteRequest["status"], string> = {
    OPEN: "bg-muted text-muted-foreground",
    YES: "bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-100",
    NO: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-100",
    REVOKED: "bg-muted text-muted-foreground",
}

/** External musicians asked for one event (managers only); loads once opened. */
export const ClubSubstitutesPanel = ({ clubId, event }: Props) => {
    const { t } = useTranslation()
    const [open, setOpen] = useState(false)
    return (
        <div className="space-y-3">
            <Button
                variant="ghost"
                size="sm"
                className="px-0"
                aria-expanded={open}
                onClick={() => setOpen((v) => !v)}
                data-testid="substitutes-toggle"
            >
                <UserPlus className="mr-1 size-4" />
                {t("substitutes.title")}
            </Button>
            {open && <SubstituteRequests clubId={clubId} event={event} />}
        </div>
    )
}

const SubstituteRequests = ({ clubId, event }: Props) => {
    const { t } = useTranslation()
    const queryClient = useQueryClient()
    const [now] = useState(() => Date.now())
    const [creating, setCreating] = useState(false)
    // The server cannot show a link again, so it lives only in this view.
    const [link, setLink] = useState<SubstituteLink | null>(null)
    const { data, isError } = $api.useQuery("get", LIST_PATH, { params: { path: { clubId, eventId: event.id } } })
    const requests = data ?? []
    const refresh = () => queryClient.invalidateQueries({ queryKey: ["get", LIST_PATH] })
    const mayRequest = canRequestSubstitute(event, now)

    return (
        <div className="space-y-3 rounded-md border p-3" data-testid="substitutes-panel">
            {isError && <p className="text-destructive text-sm">{t("substitutes.loadFailed")}</p>}
            {data && requests.length === 0 && <p className="text-muted-foreground text-sm">{t("substitutes.empty")}</p>}
            <ul className="divide-y">
                {requests.map((request) => (
                    <SubstituteRow
                        key={request.id}
                        clubId={clubId}
                        eventId={event.id}
                        request={request}
                        link={link?.requestId === request.id ? link : null}
                        mayMail={mayRequest}
                        onLink={setLink}
                        onChanged={refresh}
                    />
                ))}
            </ul>
            {mayRequest &&
                (creating ? (
                    <SubstituteForm
                        clubId={clubId}
                        eventId={event.id}
                        onCancel={() => setCreating(false)}
                        onCreated={(created) => {
                            setLink(created)
                            setCreating(false)
                            refresh()
                        }}
                    />
                ) : (
                    <Button variant="outline" size="sm" onClick={() => setCreating(true)}>
                        {t("substitutes.add")}
                    </Button>
                ))}
        </div>
    )
}

type RowProps = {
    clubId: string
    eventId: string
    request: SubstituteRequest
    link: SubstituteLink | null
    mayMail: boolean
    onLink: (link: SubstituteLink) => void
    onChanged: () => void
}

const SubstituteRow = ({ clubId, eventId, request, link, mayMail, onLink, onChanged }: RowProps) => {
    const { t } = useTranslation()
    const params = { params: { path: { clubId, eventId, requestId: request.id } } }
    const renew = $api.useMutation("post", `${LIST_PATH}/{requestId}/link`, { onSuccess: onLink })
    const revoke = $api.useMutation("post", `${LIST_PATH}/{requestId}/revoke`, { onSuccess: onChanged })
    const remove = $api.useMutation("delete", `${LIST_PATH}/{requestId}`, { onSuccess: onChanged })
    const revoked = request.status === "REVOKED"
    const failed = renew.isError || revoke.isError || remove.isError

    return (
        <li className="space-y-2 py-3 first:pt-0" data-testid="substitute-row">
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                <span className="min-w-0 font-medium break-words">{request.name}</span>
                <span className="text-muted-foreground min-w-0 break-words">{request.instrument}</span>
                <span className={cn("rounded px-1.5 py-0.5 text-xs", STATUS_STYLE[request.status])}>
                    {t(`substitutes.status.${request.status}`)}
                </span>
            </div>
            {request.email && <p className="text-muted-foreground text-xs break-all">{request.email}</p>}
            {request.comment && (
                <p className="text-sm break-words whitespace-pre-wrap">„{request.comment}“</p>
            )}
            {request.parts.length > 0 && (
                <p className="text-muted-foreground text-xs break-words">
                    {t("substitutes.parts")}: {request.parts.map((p) => `${p.scoreTitle} · ${p.name}`).join(", ")}
                </p>
            )}
            {link && !revoked && (
                <LinkBox key={link.token} clubId={clubId} eventId={eventId} link={link} email={mayMail ? request.email : undefined} />
            )}
            <div className="flex flex-wrap gap-1">
                {!revoked && (
                    <>
                        <ConfirmButton
                            icon={<Link2 />}
                            label={t("substitutes.newLink")}
                            description={t("substitutes.newLinkConfirm")}
                            onConfirm={() => renew.mutate(params)}
                        />
                        <ConfirmButton
                            icon={<X />}
                            label={t("substitutes.revoke")}
                            description={t("substitutes.revokeConfirm")}
                            onConfirm={() => revoke.mutate(params)}
                        />
                    </>
                )}
                <ConfirmButton
                    icon={<Trash2 />}
                    label={t("substitutes.delete")}
                    description={t("substitutes.deleteConfirm")}
                    onConfirm={() => remove.mutate(params)}
                />
            </div>
            {failed && <p className="text-destructive text-sm">{t("substitutes.failed")}</p>}
        </li>
    )
}

type ConfirmProps = { icon: React.ReactNode; label: string; description: string; onConfirm: () => void }

const ConfirmButton = ({ icon, label, description, onConfirm }: ConfirmProps) => {
    const { t } = useTranslation()
    // AlertDialogAction does not close the dialog by itself.
    const [open, setOpen] = useState(false)
    return (
        <AlertDialog open={open} onOpenChange={setOpen}>
            <AlertDialogTrigger render={<Button variant="outline" size="sm" />}>
                {icon}
                {label}
            </AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>{label}</AlertDialogTitle>
                    <AlertDialogDescription>{description}</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                    <AlertDialogAction
                        onClick={() => {
                            setOpen(false)
                            onConfirm()
                        }}
                    >
                        {label}
                    </AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    )
}

type LinkBoxProps = { clubId: string; eventId: string; link: SubstituteLink; email?: string }

const LinkBox = ({ clubId, eventId, link, email }: LinkBoxProps) => {
    const { t } = useTranslation()
    const [copied, setCopied] = useState(false)
    const mail = $api.useMutation("post", `${LIST_PATH}/{requestId}/mail`)
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(link.url)
            setCopied(true)
        } catch {
            // clipboard unavailable — the link stays selectable in the input
        }
    }
    return (
        <div className="bg-muted/50 space-y-2 rounded-md p-3" data-testid="substitute-link">
            <p className="text-xs">{t("substitutes.linkHint")}</p>
            <Input readOnly value={link.url} aria-label={t("substitutes.link")} onFocus={(e) => e.target.select()} />
            <div className="flex flex-wrap gap-2">
                <Button size="sm" onClick={copy}>
                    <Copy />
                    {copied ? t("substitutes.copied") : t("substitutes.copy")}
                </Button>
                {email && (
                    <Button
                        size="sm"
                        variant="outline"
                        disabled={mail.isPending || mail.isSuccess}
                        onClick={() =>
                            mail.mutate({
                                params: { path: { clubId, eventId, requestId: link.requestId } },
                                body: { token: link.token },
                            })
                        }
                    >
                        <Mail />
                        {t("substitutes.sendMail")}
                    </Button>
                )}
            </div>
            {mail.isSuccess && (
                <p className="text-xs break-words" role="status">
                    {t("substitutes.mailSent", { email })}
                </p>
            )}
            {mail.isError && <p className="text-destructive text-xs">{t("substitutes.mailFailed")}</p>}
        </div>
    )
}

type FormProps = { clubId: string; eventId: string; onCancel: () => void; onCreated: (link: SubstituteLink) => void }

const SubstituteForm = ({ clubId, eventId, onCancel, onCreated }: FormProps) => {
    const { t } = useTranslation()
    const [form, setForm] = useState({ name: "", instrument: "", email: "", message: "" })
    // Part id → label, so picks stay visible while browsing other pieces.
    const [picked, setPicked] = useState<Record<string, string>>({})
    const [scoreId, setScoreId] = useState("")
    const { data: scores } = $api.useQuery("get", "/v1/clubs/{clubId}/scores", { params: { path: { clubId } } })
    const { data: score } = $api.useQuery(
        "get",
        "/v1/clubs/{clubId}/scores/{scoreId}",
        { params: { path: { clubId, scoreId } } },
        { enabled: scoreId !== "" },
    )
    const create = $api.useMutation("post", LIST_PATH, { onSuccess: onCreated })
    const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
        setForm((f) => ({ ...f, [key]: e.target.value }))
    const togglePart = (id: string, label: string) =>
        setPicked((current) => {
            const { [id]: known, ...rest } = current
            return known === undefined ? { ...current, [id]: label } : rest
        })
    const withParts = (scores ?? []).filter((s) => (s.partCount ?? 0) > 0)

    return (
        <form
            className="space-y-3"
            onSubmit={(e) => {
                e.preventDefault()
                create.mutate({ params: { path: { clubId, eventId } }, body: { ...form, partIds: Object.keys(picked) } })
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                <div className="grid gap-2">
                    <Label htmlFor={`sub-name-${eventId}`}>{t("substitutes.name")}</Label>
                    <Input id={`sub-name-${eventId}`} required maxLength={120} value={form.name} onChange={set("name")} />
                </div>
                <div className="grid gap-2">
                    <Label htmlFor={`sub-instrument-${eventId}`}>{t("substitutes.instrument")}</Label>
                    <Input
                        id={`sub-instrument-${eventId}`}
                        required
                        maxLength={120}
                        value={form.instrument}
                        onChange={set("instrument")}
                    />
                </div>
            </div>
            <div className="grid gap-2">
                <Label htmlFor={`sub-email-${eventId}`}>{t("substitutes.email")}</Label>
                <Input id={`sub-email-${eventId}`} type="email" maxLength={254} value={form.email} onChange={set("email")} />
            </div>
            <div className="grid gap-2">
                <Label htmlFor={`sub-message-${eventId}`}>{t("substitutes.message")}</Label>
                <Textarea id={`sub-message-${eventId}`} maxLength={1000} value={form.message} onChange={set("message")} />
            </div>
            {withParts.length > 0 && (
                <div className="grid gap-2">
                    <Label htmlFor={`sub-score-${eventId}`}>{t("substitutes.partsOptional")}</Label>
                    <select
                        id={`sub-score-${eventId}`}
                        className="bg-background h-9 w-full rounded-md border px-2 text-sm"
                        value={scoreId}
                        onChange={(e) => setScoreId(e.target.value)}
                    >
                        <option value="">{t("substitutes.chooseScore")}</option>
                        {withParts.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.title}
                            </option>
                        ))}
                    </select>
                    {score?.id === scoreId && (
                        <div className="grid gap-2 py-1 sm:grid-cols-2">
                            {(score.parts ?? []).map((part) => (
                                <Label key={part.id} className="font-normal">
                                    <Checkbox
                                        checked={picked[part.id ?? ""] !== undefined}
                                        onCheckedChange={() => togglePart(part.id ?? "", `${score.title} · ${part.name}`)}
                                    />
                                    <span className="min-w-0 break-words">{part.name}</span>
                                </Label>
                            ))}
                        </div>
                    )}
                    {Object.keys(picked).length > 0 && (
                        <p className="text-xs break-words" data-testid="substitute-picked">
                            {t("substitutes.picked")}: {Object.values(picked).join(", ")}
                        </p>
                    )}
                    <p className="text-muted-foreground text-xs">{t("substitutes.partsHint")}</p>
                </div>
            )}
            {create.isError && <p className="text-destructive text-sm">{t("substitutes.createFailed")}</p>}
            <div className="flex flex-wrap items-center gap-2">
                <Button type="submit" size="sm" disabled={create.isPending || !form.name.trim() || !form.instrument.trim()}>
                    {t("substitutes.create")}
                </Button>
                <Button type="button" variant="outline" size="sm" onClick={onCancel}>
                    {t("cancel")}
                </Button>
                <span className="text-muted-foreground text-xs">{t("substitutes.createHint")}</span>
            </div>
        </form>
    )
}
