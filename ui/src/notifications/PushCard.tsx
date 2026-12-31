import { useId, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { Bell, BellOff } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { useKeycloak } from "@/src/Keycloak/useKeycloak"
import { changePush, disablePush, enablePush, type PushChoice, pushChoice, PushDeniedError, pushSupport } from "./push"

/** Switches push notifications on and off for this device. */
export const PushCard = () => {
    const { t, i18n } = useTranslation()
    const userId = useKeycloak().subject ?? ""
    const support = pushSupport()
    const [choice, setChoice] = useState(() => pushChoice(userId))

    const enable = useMutation({ mutationFn: () => enablePush(userId, i18n.language), onSuccess: setChoice })
    const disable = useMutation({ mutationFn: () => disablePush(userId), onSettled: () => setChoice(undefined) })
    const change = useMutation({
        mutationFn: (next: PushChoice) => changePush(userId, next, i18n.language),
        onSuccess: (_, next) => setChoice(next),
    })
    const pending = enable.isPending || disable.isPending || change.isPending
    const problem = enable.error instanceof PushDeniedError ? "push.denied" : enable.error || change.error ? "push.failed" : undefined

    return (
        <Card>
            <CardHeader>
                <CardTitle>{t("push.title")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4 text-sm">
                <p className="text-muted-foreground">{t(support === "ok" ? "push.hint" : `push.${support}`)}</p>
                {support === "ok" && !choice && (
                    <Button disabled={pending} onClick={() => enable.mutate()}>
                        <Bell className="mr-2 size-4" />
                        {t("push.enable")}
                    </Button>
                )}
                {choice && (
                    <>
                        <Option label={t("push.events")} checked={choice.events} disabled={pending} onChange={(events) => change.mutate({ ...choice, events })} />
                        <Option label={t("push.messages")} checked={choice.messages} disabled={pending} onChange={(messages) => change.mutate({ ...choice, messages })} />
                        <Button variant="outline" disabled={pending} onClick={() => disable.mutate()}>
                            <BellOff className="mr-2 size-4" />
                            {t("push.disable")}
                        </Button>
                    </>
                )}
                {problem && <p role="alert" className="text-destructive">{t(problem)}</p>}
            </CardContent>
        </Card>
    )
}

type OptionProps = { label: string; checked: boolean; disabled: boolean; onChange: (checked: boolean) => void }

const Option = ({ label, checked, disabled, onChange }: OptionProps) => {
    const id = useId()
    return (
        <div className="flex items-center gap-2">
            <Checkbox id={id} checked={checked} disabled={disabled} onCheckedChange={(value) => onChange(value === true)} />
            <label htmlFor={id} className="py-1">{label}</label>
        </div>
    )
}
