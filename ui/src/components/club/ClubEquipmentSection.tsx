import { FC, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { format } from "date-fns";
import { ChevronDown, ChevronRight, Music, Package, Pencil, Plus, Shirt } from "lucide-react";
import { $api } from "@/src/api/client";
import type { ClubEquipment, ClubEquipmentKind } from "@/src/api/types";
import {
    countByStatus,
    EQUIPMENT_KINDS,
    EQUIPMENT_STATUSES,
    type EquipmentStatus,
    filterEquipment,
    hasStatus,
    isOverdue,
} from "@/src/utils/Equipment";
import { useDateFormat } from "@/src/hooks/useDateFormat";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { EquipmentFormDialog, EquipmentLendDialog, type EquipmentMember, EquipmentReturnDialog } from "./ClubEquipmentDialogs";

type Props = {
    clubId: string;
    // canManage marks leaders/co-leaders; everyone else only sees their own loans.
    canManage: boolean;
    members: EquipmentMember[];
};

const KIND_ICONS = { INSTRUMENT: Music, UNIFORM: Shirt, OTHER: Package };

const STATUS_STYLES: Record<Exclude<EquipmentStatus, "all">, string> = {
    available: "bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-300",
    lent: "bg-blue-100 text-blue-800 dark:bg-blue-950 dark:text-blue-300",
    overdue: "bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-300",
    maintenance: "bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-300",
    retired: "bg-muted text-muted-foreground",
};

const StatusBadge: FC<{ status: Exclude<EquipmentStatus, "all"> }> = ({ status }) => {
    const { t } = useTranslation();
    return (
        <span className={`rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ${STATUS_STYLES[status]}`}>
            {t(`equipment.status.${status}`)}
        </span>
    );
};

type ItemFacts = Pick<ClubEquipment, "kind" | "manufacturer" | "inventoryNumber" | "serialNumber" | "size">;

const useItemFacts = () => {
    const { t } = useTranslation();
    return (item: ItemFacts) =>
        [
            item.inventoryNumber,
            item.manufacturer,
            item.serialNumber && t("equipment.serial", { value: item.serialNumber }),
            item.size && t("equipment.sizeValue", { value: item.size }),
        ]
            .filter(Boolean)
            .join(" · ");
};

/** The club's instruments, uniforms and other property (Vereinsinventar). */
export const ClubEquipmentSection: FC<Props> = ({ clubId, canManage, members }) =>
    canManage ? <ManagedEquipment clubId={clubId} members={members} /> : <MyEquipment clubId={clubId} />;

const localToday = () => format(new Date(), "yyyy-MM-dd");

const MyEquipment: FC<{ clubId: string }> = ({ clubId }) => {
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const facts = useItemFacts();
    const today = localToday();
    const { data: loans, isLoading, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/equipment/mine", { params: { path: { clubId } } });

    return (
        <Card>
            <CardHeader>
                <CardTitle className="flex items-center gap-2">
                    <Package className="size-5 text-accentDark" />
                    {t("equipment.mine.title")}
                </CardTitle>
                <CardDescription>{t("equipment.mine.hint")}</CardDescription>
            </CardHeader>
            <CardContent>
                {isLoading ? (
                    <p className="text-sm text-muted-foreground">{t("equipment.loading")}</p>
                ) : isError ? (
                    <p className="text-sm text-red-600">{t("equipment.loadFailed")}</p>
                ) : !loans?.length ? (
                    <p className="text-sm text-muted-foreground">{t("equipment.mine.empty")}</p>
                ) : (
                    <ul className="space-y-2">
                        {loans.map((loan) => {
                            const Icon = KIND_ICONS[loan.kind ?? "OTHER"];
                            const itemFacts = facts(loan);
                            return (
                                <li key={loan.id} className="flex items-start gap-3 rounded-lg border p-3" data-testid="my-equipment-loan">
                                    <Icon className="mt-0.5 size-4 shrink-0 text-accentDark" />
                                    <div className="min-w-0 flex-1">
                                        <p className="font-medium break-words">{loan.name}</p>
                                        {itemFacts && <p className="text-xs break-words text-muted-foreground">{itemFacts}</p>}
                                        <p className="mt-1 text-sm">
                                            {loan.returnedOn
                                                ? t("equipment.loan.period", {
                                                      from: formatDateOnly(loan.lentOn),
                                                      to: formatDateOnly(loan.returnedOn),
                                                  })
                                                : [
                                                      t("equipment.loan.since", { from: formatDateOnly(loan.lentOn) }),
                                                      loan.dueOn && t("equipment.loan.until", { date: formatDateOnly(loan.dueOn) }),
                                                  ]
                                                      .filter(Boolean)
                                                      .join(" · ")}
                                        </p>
                                    </div>
                                    {!loan.returnedOn && <StatusBadge status={isOverdue(loan, today) ? "overdue" : "lent"} />}
                                </li>
                            );
                        })}
                    </ul>
                )}
            </CardContent>
        </Card>
    );
};

type OpenDialog = { type: "form"; item?: ClubEquipment } | { type: "lend" | "return"; item: ClubEquipment };

const ManagedEquipment: FC<{ clubId: string; members: EquipmentMember[] }> = ({ clubId, members }) => {
    const { t } = useTranslation();
    const today = localToday();
    const [search, setSearch] = useState("");
    const [kind, setKind] = useState<ClubEquipmentKind | "all">("all");
    const [status, setStatus] = useState<EquipmentStatus>("all");
    const [expanded, setExpanded] = useState<string>();
    const [dialog, setDialog] = useState<OpenDialog>();

    const { data, isLoading, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/equipment", { params: { path: { clubId } } });
    const items = useMemo(() => data ?? [], [data]);
    const counts = useMemo(() => countByStatus(items, today), [items, today]);
    const visible = useMemo(() => filterEquipment(items, { search, kind, status }, today), [items, search, kind, status, today]);
    const closeDialog = () => setDialog(undefined);

    return (
        <div className="space-y-4">
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <Package className="size-5 text-accentDark" />
                        {t("equipment.title")}
                    </CardTitle>
                    <CardDescription>{t("equipment.hint")}</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <Button onClick={() => setDialog({ type: "form" })}>
                        <Plus className="size-4" />
                        {t("equipment.add")}
                    </Button>
                    {items.length > 0 && (
                        <>
                            <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-6">
                                {EQUIPMENT_STATUSES.map((value) => (
                                    <button
                                        key={value}
                                        type="button"
                                        aria-pressed={status === value}
                                        onClick={() => setStatus(value)}
                                        data-testid={`equipment-status-${value}`}
                                        className={`rounded-lg border px-3 py-2 text-left transition ${
                                            status === value ? "border-accentDark bg-accentDark/10" : "hover:bg-muted/40"
                                        }`}
                                    >
                                        <span className="block text-xl font-semibold tabular-nums">{counts[value]}</span>
                                        <span className="block text-xs text-muted-foreground">{t(`equipment.status.${value}`)}</span>
                                    </button>
                                ))}
                            </div>
                            <div className="flex flex-col gap-2 sm:flex-row">
                                <Input
                                    type="search"
                                    className="sm:flex-1"
                                    aria-label={t("equipment.search")}
                                    placeholder={t("equipment.search")}
                                    value={search}
                                    onChange={(e) => setSearch(e.target.value)}
                                />
                                <Select value={kind} onValueChange={(value) => setKind(value as ClubEquipmentKind | "all")}>
                                    <SelectTrigger className="w-full sm:w-44" aria-label={t("equipment.kindFilter")}>
                                        <SelectValue>{kind === "all" ? t("equipment.allKinds") : t(`equipment.kind.${kind}`)}</SelectValue>
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectItem value="all">{t("equipment.allKinds")}</SelectItem>
                                        {EQUIPMENT_KINDS.map((value) => (
                                            <SelectItem key={value} value={value}>
                                                {t(`equipment.kind.${value}`)}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        </>
                    )}
                </CardContent>
            </Card>

            {isLoading ? (
                <p className="text-sm text-muted-foreground">{t("equipment.loading")}</p>
            ) : isError ? (
                <p className="text-sm text-red-600">{t("equipment.loadFailed")}</p>
            ) : visible.length === 0 ? (
                <p className="text-sm text-muted-foreground">{t(items.length === 0 ? "equipment.empty" : "equipment.noMatch")}</p>
            ) : (
                <ul className="space-y-2">
                    {visible.map((item) => (
                        <EquipmentRow
                            key={item.id}
                            clubId={clubId}
                            item={item}
                            today={today}
                            expanded={expanded === item.id}
                            onToggle={() => setExpanded((open) => (open === item.id ? undefined : item.id))}
                            onOpen={setDialog}
                        />
                    ))}
                </ul>
            )}

            {dialog?.type === "form" && <EquipmentFormDialog clubId={clubId} item={dialog.item} onClose={closeDialog} />}
            {dialog?.type === "lend" && (
                <EquipmentLendDialog clubId={clubId} item={dialog.item} members={members} today={today} onClose={closeDialog} />
            )}
            {dialog?.type === "return" && <EquipmentReturnDialog clubId={clubId} item={dialog.item} today={today} onClose={closeDialog} />}
        </div>
    );
};

type RowProps = {
    clubId: string;
    item: ClubEquipment;
    today: string;
    expanded: boolean;
    onToggle: () => void;
    onOpen: (dialog: OpenDialog) => void;
};

const EquipmentRow: FC<RowProps> = ({ clubId, item, today, expanded, onToggle, onOpen }) => {
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const facts = useItemFacts()(item);
    const Icon = KIND_ICONS[item.kind ?? "OTHER"];
    const loan = item.currentLoan;
    // "overdue" already says that the item is on loan.
    const badges = (["available", "lent", "overdue", "maintenance", "retired"] as const).filter(
        (status) => hasStatus(item, status, today) && !(status === "lent" && hasStatus(item, "overdue", today)),
    );

    return (
        <li className="rounded-lg border" data-testid="equipment-item">
            <div className="flex flex-col gap-2 p-3 sm:flex-row sm:items-center">
                <button type="button" aria-expanded={expanded} className="flex min-w-0 flex-1 items-start gap-3 text-left" onClick={onToggle}>
                    {expanded ? <ChevronDown className="mt-1 size-4 shrink-0" /> : <ChevronRight className="mt-1 size-4 shrink-0" />}
                    <Icon className="mt-1 size-4 shrink-0 text-accentDark" />
                    <span className="min-w-0 flex-1">
                        <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                            <span className="font-medium break-words">{item.name}</span>
                            {badges.map((status) => (
                                <StatusBadge key={status} status={status} />
                            ))}
                        </span>
                        {facts && <span className="block text-xs break-words text-muted-foreground">{facts}</span>}
                        {loan && (
                            <span className="mt-1 block text-sm break-words">
                                {[
                                    t("equipment.loan.current", { name: loan.borrowerName, from: formatDateOnly(loan.lentOn) }),
                                    loan.dueOn && t("equipment.loan.until", { date: formatDateOnly(loan.dueOn) }),
                                ]
                                    .filter(Boolean)
                                    .join(" · ")}
                            </span>
                        )}
                    </span>
                </button>
                {loan ? (
                    <Button variant="outline" size="sm" className="self-end sm:self-center" onClick={() => onOpen({ type: "return", item })}>
                        {t("equipment.loan.return")}
                    </Button>
                ) : (
                    !item.retired && (
                        <Button variant="outline" size="sm" className="self-end sm:self-center" onClick={() => onOpen({ type: "lend", item })}>
                            {t("equipment.loan.lend")}
                        </Button>
                    )
                )}
            </div>
            {expanded && <EquipmentDetails clubId={clubId} item={item} onEdit={() => onOpen({ type: "form", item })} />}
        </li>
    );
};

const EquipmentDetails: FC<{ clubId: string; item: ClubEquipment; onEdit: () => void }> = ({ clubId, item, onEdit }) => {
    const { t } = useTranslation();
    const { formatDateOnly } = useDateFormat();
    const { data: loans, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/equipment/{equipmentId}/loans", {
        params: { path: { clubId, equipmentId: item.id ?? "" } },
    });

    return (
        <div className="space-y-3 border-t p-3 text-sm">
            <div className="flex items-start justify-between gap-3">
                <div className="min-w-0 space-y-1">
                    {item.nextMaintenance && <p>{t("equipment.maintenanceOn", { date: formatDateOnly(item.nextMaintenance) })}</p>}
                    {item.conditionNote && <p className="break-words whitespace-pre-wrap">{item.conditionNote}</p>}
                    <p className="font-medium">{t("equipment.loan.history")}</p>
                </div>
                <Button variant="outline" size="sm" onClick={onEdit}>
                    <Pencil className="size-4" />
                    {t("equipment.edit")}
                </Button>
            </div>
            {isError ? (
                <p className="text-red-600">{t("equipment.loadFailed")}</p>
            ) : (
                loans && (
                    <ul className="space-y-1" data-testid="equipment-history">
                        {loans.length === 0 && <li className="text-muted-foreground">{t("equipment.loan.never")}</li>}
                        {loans.map((loan) => (
                            <li key={loan.id} className="flex flex-col sm:flex-row sm:gap-3">
                                <span className="shrink-0 text-muted-foreground tabular-nums sm:w-48">
                                    {t("equipment.loan.period", {
                                        from: formatDateOnly(loan.lentOn),
                                        to: loan.returnedOn ? formatDateOnly(loan.returnedOn) : t("equipment.loan.open"),
                                    })}
                                </span>
                                <span className="min-w-0 break-words">
                                    {loan.borrowerName}
                                    {loan.note && <span className="text-muted-foreground"> ({loan.note})</span>}
                                </span>
                            </li>
                        ))}
                    </ul>
                )
            )}
        </div>
    );
};
