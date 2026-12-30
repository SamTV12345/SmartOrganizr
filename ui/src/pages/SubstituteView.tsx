import { useState } from "react"
import { useTranslation } from "react-i18next"
import { useQueryClient } from "@tanstack/react-query"
import { CalendarDays, Check, FileDown, Loader2, MapPin, Music, X } from "lucide-react"
import { $api } from "@/src/api/client"
import type { components } from "@/src/api/schema"
import { apiURL } from "@/src/Keycloak"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { useDateFormat } from "@/src/hooks/useDateFormat"
import { substitutePartUrl } from "@/src/utils/Substitutes"

type SubstituteRequest = components["schemas"]["dto.SubstitutePublicDto"]

/** Public page behind a substitute link. Rendered without login and outside the app chrome. */
export const SubstituteView = ({ token }: { token: string }) => {
    const { t } = useTranslation()
    const { data, error, isLoading, refetch } = $api.useQuery(
        "get",
        "/public/substitutes/{token}",
        { params: { path: { token } } },
        { retry: false, enabled: token !== "" },
    )
    // Unknown, expired and revoked links share one answer from the server.
    const invalid = token === "" || String(error) === "not found"

    return (
        <main className="flex min-h-dvh items-center justify-center p-4">
            <Card className="w-full max-w-xl">
                {data ? (
                    <SubstituteRequestCard token={token} request={data} />
                ) : isLoading ? (
                    <CardContent className="flex justify-center py-8">
                        <Loader2 className="size-6 animate-spin" aria-label={t("loading")} />
                    </CardContent>
                ) : (
                    <CardHeader>
                        <CardTitle>{t(invalid ? "substitutes.public.invalidTitle" : "substitutes.public.loadFailed")}</CardTitle>
                        {invalid ? (
                            <CardDescription>{t("substitutes.public.invalidHint")}</CardDescription>
                        ) : (
                            <Button variant="outline" className="mt-2 w-fit" onClick={() => refetch()}>
                                {t("substitutes.public.retry")}
                            </Button>
                        )}
                    </CardHeader>
                )}
            </Card>
        </main>
    )
}

const SubstituteRequestCard = ({ token, request }: { token: string; request: SubstituteRequest }) => {
    const { t } = useTranslation()
    const { formatDateTime } = useDateFormat()
    const queryClient = useQueryClient()
    const [comment, setComment] = useState(request.comment ?? "")
    const path = { params: { path: { token } } }
    const queryKey = $api.queryOptions("get", "/public/substitutes/{token}", path).queryKey
    const answer = $api.useMutation("put", "/public/substitutes/{token}/response", {
        onSuccess: (updated) => queryClient.setQueryData(queryKey, updated),
        // The event may have started or been cancelled, or the link revoked, meanwhile.
        onError: () => queryClient.invalidateQueries({ queryKey }),
    })
    const send = (status: "YES" | "NO") => answer.mutate({ ...path, body: { status, comment } })

    return (
        <>
            <CardHeader>
                <CardDescription>{t("substitutes.public.intro", { club: request.clubName })}</CardDescription>
                <CardTitle className="text-xl break-words">{request.summary}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-5">
                <ul className="space-y-2 text-sm">
                    <li className="flex gap-2">
                        <CalendarDays className="mt-0.5 size-4 shrink-0" />
                        <span>
                            {formatDateTime(request.startDate)}
                            {request.endDate ? ` – ${formatDateTime(request.endDate)}` : ""}
                        </span>
                    </li>
                    {request.location && (
                        <li className="flex gap-2">
                            <MapPin className="mt-0.5 size-4 shrink-0" />
                            <span className="min-w-0 break-words">{request.location}</span>
                        </li>
                    )}
                    <li className="flex gap-2">
                        <Music className="mt-0.5 size-4 shrink-0" />
                        <span className="min-w-0 break-words">{request.instrument}</span>
                    </li>
                </ul>

                {request.message && (
                    <p className="bg-muted rounded-md p-3 text-sm break-words whitespace-pre-wrap">{request.message}</p>
                )}

                {request.cancelled && (
                    <p className="text-destructive text-sm font-medium">{t("substitutes.public.cancelled")}</p>
                )}
                {request.status !== "OPEN" && (
                    <p className="text-sm font-medium" role="status" data-testid="substitute-status">
                        {t(`substitutes.public.answered.${request.status}`)}
                    </p>
                )}

                {request.canAnswer ? (
                    <div className="space-y-3">
                        <div className="grid gap-2">
                            <Label htmlFor="substitute-comment">{t("substitutes.public.comment")}</Label>
                            <Textarea
                                id="substitute-comment"
                                maxLength={500}
                                value={comment}
                                onChange={(e) => setComment(e.target.value)}
                            />
                        </div>
                        <div className="grid grid-cols-2 gap-2">
                            <Button
                                size="lg"
                                variant={request.status === "NO" ? "outline" : "default"}
                                disabled={answer.isPending}
                                onClick={() => send("YES")}
                            >
                                <Check />
                                {t("substitutes.public.accept")}
                            </Button>
                            <Button size="lg" variant="outline" disabled={answer.isPending} onClick={() => send("NO")}>
                                <X />
                                {t("substitutes.public.decline")}
                            </Button>
                        </div>
                        <p className="text-muted-foreground text-xs">{t("substitutes.public.changeHint")}</p>
                    </div>
                ) : (
                    !request.cancelled && <p className="text-muted-foreground text-sm">{t("substitutes.public.closed")}</p>
                )}
                {answer.isError && <p className="text-destructive text-sm">{t("substitutes.public.answerFailed")}</p>}

                {request.partCount > 0 && (
                    <section className="space-y-2 border-t pt-4">
                        <h2 className="text-sm font-medium">{t("substitutes.public.parts")}</h2>
                        {request.status === "YES" ? (
                            <ul className="space-y-2">
                                {request.parts.map((part) => (
                                    <li key={part.id}>
                                        <a
                                            className="hover:bg-muted flex items-center gap-2 rounded-md border p-3 text-sm"
                                            href={substitutePartUrl(apiURL, token, part.id)}
                                            rel="noreferrer"
                                            download
                                        >
                                            <FileDown className="size-4 shrink-0" />
                                            <span className="min-w-0 break-words">
                                                {part.scoreTitle} · {part.name}
                                            </span>
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="text-muted-foreground text-sm">
                                {t("substitutes.public.partsLocked", { count: request.partCount })}
                            </p>
                        )}
                    </section>
                )}
            </CardContent>
        </>
    )
}
