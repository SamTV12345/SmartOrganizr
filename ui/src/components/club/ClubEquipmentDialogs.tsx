import { FC, FormEvent, ReactNode, useState } from "react";
import { useTranslation } from "react-i18next";
import { useQueryClient } from "@tanstack/react-query";
import { $api } from "@/src/api/client";
import type { ClubEquipment, ClubEquipmentKind } from "@/src/api/types";
import { EQUIPMENT_KINDS, equipmentErrorKey } from "@/src/utils/Equipment";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";

const EQUIPMENT_KEY = ["get", "/v1/clubs/{clubId}/equipment"];
const LOANS_KEY = ["get", "/v1/clubs/{clubId}/equipment/{equipmentId}/loans"];

/** Reloads the list and any open loan history after a change. */
const useEquipmentRefresh = () => {
    const queryClient = useQueryClient();
    return () => {
        void queryClient.invalidateQueries({ queryKey: EQUIPMENT_KEY });
        void queryClient.invalidateQueries({ queryKey: LOANS_KEY });
    };
};

type FormDialogProps = {
    title: string;
    description?: string;
    submitLabel: string;
    canSubmit: boolean;
    pending: boolean;
    error: unknown;
    onSubmit: () => void;
    onClose: () => void;
    children: ReactNode;
};

const FormDialog: FC<FormDialogProps> = ({ title, description, submitLabel, canSubmit, pending, error, onSubmit, onClose, children }) => {
    const { t } = useTranslation();
    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (canSubmit && !pending) onSubmit();
    };
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent className="sm:max-w-lg">
                <form className="grid gap-4" onSubmit={submit}>
                    <DialogHeader className="pr-8">
                        <DialogTitle>{title}</DialogTitle>
                        {description && <DialogDescription>{description}</DialogDescription>}
                    </DialogHeader>
                    {children}
                    {!!error && (
                        <p role="alert" className="text-sm text-destructive">
                            {t(equipmentErrorKey(error))}
                        </p>
                    )}
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={onClose}>
                            {t("cancel")}
                        </Button>
                        <Button type="submit" disabled={!canSubmit || pending}>
                            {submitLabel}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
};

const Field: FC<{ id: string; label: string; children: ReactNode }> = ({ id, label, children }) => (
    <div className="grid content-start gap-2">
        <Label htmlFor={id}>{label}</Label>
        {children}
    </div>
);

type EquipmentFormProps = {
    clubId: string;
    /** Edits this item; leave out to create a new one. */
    item?: ClubEquipment;
    onClose: () => void;
};

export const EquipmentFormDialog: FC<EquipmentFormProps> = ({ clubId, item, onClose }) => {
    const { t } = useTranslation();
    const refresh = useEquipmentRefresh();
    const [kind, setKind] = useState<ClubEquipmentKind>(item?.kind ?? "INSTRUMENT");
    const [name, setName] = useState(item?.name ?? "");
    const [manufacturer, setManufacturer] = useState(item?.manufacturer ?? "");
    const [serialNumber, setSerialNumber] = useState(item?.serialNumber ?? "");
    const [inventoryNumber, setInventoryNumber] = useState(item?.inventoryNumber ?? "");
    const [size, setSize] = useState(item?.size ?? "");
    const [conditionNote, setConditionNote] = useState(item?.conditionNote ?? "");
    const [nextMaintenance, setNextMaintenance] = useState(item?.nextMaintenance ?? "");
    const [retired, setRetired] = useState(item?.retired ?? false);

    const onSuccess = () => {
        refresh();
        onClose();
    };
    const create = $api.useMutation("post", "/v1/clubs/{clubId}/equipment", { onSuccess });
    const update = $api.useMutation("put", "/v1/clubs/{clubId}/equipment/{equipmentId}", { onSuccess });

    const submit = () => {
        const body = { kind, name, manufacturer, serialNumber, inventoryNumber, size, conditionNote, nextMaintenance, retired };
        if (item?.id) {
            update.mutate({ params: { path: { clubId, equipmentId: item.id } }, body });
        } else {
            create.mutate({ params: { path: { clubId } }, body });
        }
    };

    return (
        <FormDialog
            title={item ? t("equipment.edit") : t("equipment.add")}
            submitLabel={t("save")}
            canSubmit={name.trim() !== ""}
            pending={create.isPending || update.isPending}
            error={create.error ?? update.error}
            onSubmit={submit}
            onClose={onClose}
        >
            <div className="grid gap-4 sm:grid-cols-2">
                <Field id="equipment-kind" label={t("equipment.field.kind")}>
                    <Select value={kind} onValueChange={(value) => setKind(value as ClubEquipmentKind)}>
                        <SelectTrigger id="equipment-kind" className="w-full">
                            <SelectValue>{t(`equipment.kind.${kind}`)}</SelectValue>
                        </SelectTrigger>
                        <SelectContent>
                            {EQUIPMENT_KINDS.map((value) => (
                                <SelectItem key={value} value={value}>
                                    {t(`equipment.kind.${value}`)}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </Field>
                <Field id="equipment-name" label={t("equipment.field.name")}>
                    <Input id="equipment-name" value={name} maxLength={255} required onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field id="equipment-manufacturer" label={t("equipment.field.manufacturer")}>
                    <Input id="equipment-manufacturer" value={manufacturer} maxLength={255} onChange={(e) => setManufacturer(e.target.value)} />
                </Field>
                <Field id="equipment-serial" label={t("equipment.field.serialNumber")}>
                    <Input id="equipment-serial" value={serialNumber} maxLength={255} onChange={(e) => setSerialNumber(e.target.value)} />
                </Field>
                <Field id="equipment-number" label={t("equipment.field.inventoryNumber")}>
                    <Input id="equipment-number" value={inventoryNumber} maxLength={100} onChange={(e) => setInventoryNumber(e.target.value)} />
                </Field>
                {kind === "UNIFORM" && (
                    <Field id="equipment-size" label={t("equipment.field.size")}>
                        <Input id="equipment-size" value={size} maxLength={50} onChange={(e) => setSize(e.target.value)} />
                    </Field>
                )}
                <Field id="equipment-maintenance" label={t("equipment.field.nextMaintenance")}>
                    <Input id="equipment-maintenance" type="date" value={nextMaintenance} onChange={(e) => setNextMaintenance(e.target.value)} />
                </Field>
            </div>
            <Field id="equipment-note" label={t("equipment.field.conditionNote")}>
                <Textarea id="equipment-note" value={conditionNote} maxLength={1000} onChange={(e) => setConditionNote(e.target.value)} />
            </Field>
            {item && (
                <div className="space-y-1">
                    <div className="flex items-center gap-2">
                        <Checkbox
                            id="equipment-retired"
                            checked={retired}
                            disabled={!!item.currentLoan}
                            onCheckedChange={(value) => setRetired(value === true)}
                        />
                        <Label htmlFor="equipment-retired">{t("equipment.field.retired")}</Label>
                    </div>
                    {item.currentLoan && <p className="text-xs text-muted-foreground">{t("equipment.field.retiredOnLoan")}</p>}
                </div>
            )}
        </FormDialog>
    );
};

export type EquipmentMember = { id: string; name: string };

const OTHER_PERSON = "__other__";

type LendProps = { clubId: string; item: ClubEquipment; members: EquipmentMember[]; today: string; onClose: () => void };

export const EquipmentLendDialog: FC<LendProps> = ({ clubId, item, members, today, onClose }) => {
    const { t } = useTranslation();
    const refresh = useEquipmentRefresh();
    const [borrower, setBorrower] = useState<string | null>(null);
    const [borrowerName, setBorrowerName] = useState("");
    const [lentOn, setLentOn] = useState(today);
    const [dueOn, setDueOn] = useState("");
    const [note, setNote] = useState("");

    const lend = $api.useMutation("post", "/v1/clubs/{clubId}/equipment/{equipmentId}/loans", {
        onSuccess: () => {
            refresh();
            onClose();
        },
        // Someone else may have been faster; show the current state behind the dialog.
        onError: refresh,
    });

    const isOther = borrower === OTHER_PERSON;
    const hasBorrower = isOther ? borrowerName.trim() !== "" : borrower !== null;
    const datesValid = lentOn !== "" && lentOn <= today && (dueOn === "" || dueOn >= lentOn);
    const label = isOther ? t("equipment.loan.otherPerson") : members.find((member) => member.id === borrower)?.name;

    return (
        <FormDialog
            title={t("equipment.loan.lend")}
            description={item.name}
            submitLabel={t("equipment.loan.lend")}
            canSubmit={hasBorrower && datesValid}
            pending={lend.isPending}
            error={lend.error}
            onSubmit={() =>
                lend.mutate({
                    params: { path: { clubId, equipmentId: item.id ?? "" } },
                    body: { ...(isOther ? { borrowerName } : { userId: borrower ?? "" }), lentOn, dueOn, note },
                })
            }
            onClose={onClose}
        >
            <Field id="loan-borrower" label={t("equipment.loan.borrower")}>
                <Select value={borrower} onValueChange={(value) => setBorrower(value as string | null)}>
                    <SelectTrigger id="loan-borrower" className="w-full">
                        <SelectValue>{label ?? t("equipment.loan.choose")}</SelectValue>
                    </SelectTrigger>
                    <SelectContent alignItemWithTrigger={false}>
                        <SelectItem value={OTHER_PERSON}>{t("equipment.loan.otherPerson")}</SelectItem>
                        {members.map((member) => (
                            <SelectItem key={member.id} value={member.id}>
                                {member.name}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            </Field>
            {isOther && (
                <Field id="loan-borrower-name" label={t("equipment.loan.borrowerName")}>
                    <Input id="loan-borrower-name" value={borrowerName} maxLength={255} onChange={(e) => setBorrowerName(e.target.value)} />
                </Field>
            )}
            <div className="grid gap-4 sm:grid-cols-2">
                <Field id="loan-lent-on" label={t("equipment.loan.lentOn")}>
                    <Input id="loan-lent-on" type="date" value={lentOn} max={today} required onChange={(e) => setLentOn(e.target.value)} />
                </Field>
                <Field id="loan-due-on" label={t("equipment.loan.dueOn")}>
                    <Input id="loan-due-on" type="date" value={dueOn} min={lentOn || undefined} onChange={(e) => setDueOn(e.target.value)} />
                </Field>
            </div>
            <Field id="loan-note" label={t("equipment.loan.note")}>
                <Input id="loan-note" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />
            </Field>
        </FormDialog>
    );
};

type ReturnProps = { clubId: string; item: ClubEquipment; today: string; onClose: () => void };

export const EquipmentReturnDialog: FC<ReturnProps> = ({ clubId, item, today, onClose }) => {
    const { t } = useTranslation();
    const refresh = useEquipmentRefresh();
    const [returnedOn, setReturnedOn] = useState(today);
    // Kept from opening time, so a refetch after an error cannot blank the dialog.
    const [loan] = useState(item.currentLoan);
    const lentOn = loan?.lentOn ?? "";

    const giveBack = $api.useMutation("post", "/v1/clubs/{clubId}/equipment/{equipmentId}/loans/{loanId}/return", {
        onSuccess: () => {
            refresh();
            onClose();
        },
        onError: refresh,
    });

    return (
        <FormDialog
            title={t("equipment.loan.return")}
            description={[item.name, loan?.borrowerName].filter(Boolean).join(" · ")}
            submitLabel={t("equipment.loan.return")}
            canSubmit={returnedOn !== "" && returnedOn >= lentOn && returnedOn <= today}
            pending={giveBack.isPending}
            error={giveBack.error}
            onSubmit={() =>
                giveBack.mutate({
                    params: { path: { clubId, equipmentId: item.id ?? "", loanId: loan?.id ?? "" } },
                    body: { returnedOn },
                })
            }
            onClose={onClose}
        >
            <Field id="loan-returned-on" label={t("equipment.loan.returnedOn")}>
                <Input
                    id="loan-returned-on"
                    type="date"
                    value={returnedOn}
                    min={lentOn || undefined}
                    max={today}
                    required
                    onChange={(e) => setReturnedOn(e.target.value)}
                />
            </Field>
        </FormDialog>
    );
};
