import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { guessSectionId } from "@/src/utils/ScoreParts"
import { type Collection, type CollectionPage, MAX_PAGES } from "./collection"
import { type PageActions, PartCard, type Section, SkippedPages } from "./PartCard"
import { partsOf, type SplitPage, suggestParts, toggleSkipped, toggleStart } from "./suggestParts"
import { type CollectionState, useCollection } from "./useCollection"

export interface SplitResult {
    file: File
    name: string
    sectionId: string
}

type Props = { file: File; sections: Section[]; onClose: () => void; onSplit: (parts: SplitResult[]) => void }

/** Splits a PDF with many parts: suggests names and pages, which can be changed before the upload. */
export const SplitDialog = ({ file, sections, onClose, onSplit }: Props) => {
    const { t } = useTranslation()
    const state = useCollection(file)
    return (
        <Dialog open disablePointerDismissal onOpenChange={(open) => !open && onClose()}>
            <DialogContent className="flex max-h-[92dvh] flex-col gap-3 sm:max-w-3xl">
                <DialogHeader>
                    <DialogTitle>{t("scoreSplit.title")}</DialogTitle>
                    <DialogDescription>{t("scoreSplit.description")}</DialogDescription>
                </DialogHeader>
                {state.status === "ready" ? (
                    <Review collection={state.collection} pages={state.pages} sections={sections} onSplit={onSplit} />
                ) : (
                    <Progress state={state} />
                )}
            </DialogContent>
        </Dialog>
    )
}

const Progress = ({ state }: { state: Exclude<CollectionState, { status: "ready" }> }) => {
    const { t } = useTranslation()
    if (state.status === "failed") return <p role="alert" className="text-destructive">{t("scoreSplit.failed")}</p>
    if (state.status === "tooMany") return <p role="alert" className="text-destructive">{t("scoreSplit.tooMany", { count: MAX_PAGES })}</p>
    const share = state.status === "reading" ? state.done / state.total : 0
    return (
        <div className="space-y-3 py-6">
            <p role="status" className="flex items-center gap-2 text-sm">
                <Loader2 className="size-4 shrink-0 animate-spin" />
                {state.status === "reading" ? t("scoreSplit.reading", { current: state.done + 1, total: state.total }) : t("scoreSplit.opening")}
            </p>
            <div className="bg-muted h-2 overflow-hidden rounded-full">
                <div className="bg-primary h-full transition-[width]" style={{ width: `${share * 100}%` }} />
            </div>
        </div>
    )
}

type ReviewProps = { collection: Collection; pages: CollectionPage[]; sections: Section[]; onSplit: Props["onSplit"] }

const Review = ({ collection, pages, sections, onSplit }: ReviewProps) => {
    const { t } = useTranslation()
    const guess = (name: string, german = "") => guessSectionId(name, sections) ?? guessSectionId(german, sections)
    const [split, setSplit] = useState(() => suggestParts(pages, (part) => guess(part.name, part.german)))
    const [large, setLarge] = useState<{ index: number; url: string }>()
    const [state, setState] = useState<"idle" | "splitting" | "failed">("idle")
    const parts = partsOf(split)

    const change = (index: number, values: Partial<SplitPage>) => setSplit((all) => all.map((page, i) => (i === index ? { ...page, ...values } : page)))
    const actions: PageActions = {
        onStart: (index) => setSplit((all) => toggleStart(all, index)),
        onSkip: (index) => setSplit((all) => toggleSkipped(all, index)),
        onEnlarge: (index) => void collection.draw(index, 1400).then((url) => setLarge({ index, url })),
    }

    const upload = async () => {
        setState("splitting")
        try {
            const results: SplitResult[] = []
            for (const { name, sectionId, pages } of parts) {
                const blob = await collection.extract(pages)
                results.push({ file: new File([blob], `${name}.pdf`, { type: "application/pdf" }), name: name.trim(), sectionId })
            }
            onSplit(results)
        } catch (error) {
            console.error(error)
            setState("failed")
        }
    }

    if (large) {
        return (
            <>
                <div className="flex items-center justify-between">
                    <span className="font-medium">{t("scoreSplit.page", { number: large.index + 1 })}</span>
                    <Button variant="outline" onClick={() => setLarge(undefined)}>{t("scoreSplit.back")}</Button>
                </div>
                <div className="min-h-0 overflow-auto rounded border">
                    <img src={large.url} alt={t("scoreSplit.page", { number: large.index + 1 })} className="w-full" />
                </div>
            </>
        )
    }
    return (
        <>
            <div className="-mx-1 min-h-0 flex-1 space-y-3 overflow-y-auto px-1">
                {parts.map((part) => (
                    <PartCard
                        key={part.start}
                        part={part}
                        pages={pages}
                        sections={sections}
                        actions={actions}
                        onName={(name) => change(part.start, { name })}
                        onNameDone={() => part.sectionId || change(part.start, { sectionId: guess(part.name) ?? "" })}
                        onSection={(sectionId) => change(part.start, { sectionId })}
                    />
                ))}
                <SkippedPages pages={pages} skipped={split.flatMap((page, i) => (page.skipped ? [i] : []))} actions={actions} />
            </div>
            {state === "failed" && <p role="alert" className="text-destructive text-sm">{t("scoreSplit.splitFailed")}</p>}
            <Button disabled={state === "splitting" || parts.length === 0 || parts.some((part) => !part.name.trim())} onClick={() => void upload()}>
                {state === "splitting" && <Loader2 className="mr-2 size-4 animate-spin" />}
                {state === "splitting" ? t("scoreSplit.splitting") : t("scoreSplit.upload", { count: parts.length })}
            </Button>
        </>
    )
}
