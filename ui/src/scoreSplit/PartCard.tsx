import type { ReactNode } from "react"
import { useTranslation } from "react-i18next"
import { EyeOff, Link2, Scissors, Undo2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { CollectionPage } from "./collection"
import type { SplitPart } from "./suggestParts"

export type Section = { id?: string; name?: string }

export interface PageActions {
    onStart: (index: number) => void
    onSkip: (index: number) => void
    onEnlarge: (index: number) => void
}

/** "3–5, 7" for the pages 2, 3, 4 and 6, which count from 0. */
export const pageList = (pages: number[]): string => {
    const ranges: [number, number][] = []
    for (const page of pages) {
        const last = ranges[ranges.length - 1]
        if (last && last[1] === page - 1) last[1] = page
        else ranges.push([page, page])
    }
    return ranges.map(([from, to]) => (from === to ? `${from + 1}` : `${from + 1}–${to + 1}`)).join(", ")
}

type Props = {
    part: SplitPart
    pages: CollectionPage[]
    sections: Section[]
    actions: PageActions
    onName: (name: string) => void
    onNameDone: () => void
    onSection: (sectionId: string) => void
}

/** One suggested part: the heading as printed, to compare it with the name, and its pages. */
export const PartCard = ({ part, pages, sections, actions, onName, onNameDone, onSection }: Props) => {
    const { t } = useTranslation()
    const missing = !part.name.trim()
    return (
        <section aria-label={part.name || t("scoreSplit.nameMissing")} className="space-y-2 rounded-lg border p-3" data-testid="split-part">
            <img src={pages[part.start].heading} alt="" className="max-h-24 w-full sm:max-h-28 rounded border bg-white object-cover object-top" />
            <div className="flex flex-wrap gap-2">
                <Input
                    className="min-w-48 flex-1"
                    aria-label={t("scoreSplit.name")}
                    aria-invalid={missing}
                    placeholder={t("scoreSplit.nameMissing")}
                    value={part.name}
                    onChange={(e) => onName(e.target.value)}
                    onBlur={onNameDone}
                />
                <select
                    className="bg-background h-10 rounded-md border px-2 text-sm"
                    aria-label={t("scoreSplit.section")}
                    value={part.sectionId}
                    onChange={(e) => onSection(e.target.value)}
                >
                    <option value="">{t("scores.noSection")}</option>
                    {sections.map((section) => (
                        <option key={section.id} value={section.id}>{section.name}</option>
                    ))}
                </select>
            </div>
            <p className="text-muted-foreground text-xs">{t("scoreSplit.pages", { count: part.pages.length, list: pageList(part.pages) })}</p>
            <ul className="flex flex-wrap gap-3">
                {part.pages.map((index) => (
                    <PageTile key={index} index={index} page={pages[index]} onEnlarge={actions.onEnlarge}>
                        {index === part.start ? (
                            index > 0 && <TileButton label={t("scoreSplit.join", { number: index + 1 })} onClick={() => actions.onStart(index)}><Link2 /></TileButton>
                        ) : (
                            <TileButton label={t("scoreSplit.startsHere", { number: index + 1 })} onClick={() => actions.onStart(index)}><Scissors /></TileButton>
                        )}
                        <TileButton label={t("scoreSplit.skip", { number: index + 1 })} onClick={() => actions.onSkip(index)}><EyeOff /></TileButton>
                    </PageTile>
                ))}
            </ul>
        </section>
    )
}

export const SkippedPages = ({ pages, skipped, actions }: { pages: CollectionPage[]; skipped: number[]; actions: PageActions }) => {
    const { t } = useTranslation()
    if (skipped.length === 0) return null
    return (
        <section aria-label={t("scoreSplit.skipped")} className="space-y-2 rounded-lg border border-dashed p-3">
            <h3 className="text-sm font-medium">{t("scoreSplit.skipped")}</h3>
            <p className="text-muted-foreground text-xs">{t("scoreSplit.skippedHint")}</p>
            <ul className="flex flex-wrap gap-3">
                {skipped.map((index) => (
                    <PageTile key={index} index={index} page={pages[index]} onEnlarge={actions.onEnlarge}>
                        <TileButton label={t("scoreSplit.keep", { number: index + 1 })} onClick={() => actions.onSkip(index)}><Undo2 /></TileButton>
                    </PageTile>
                ))}
            </ul>
        </section>
    )
}

type TileProps = { index: number; page: CollectionPage; onEnlarge: (index: number) => void; children: ReactNode }

const PageTile = ({ index, page, onEnlarge, children }: TileProps) => {
    const { t } = useTranslation()
    return (
        <li className="flex items-center gap-2 text-xs">
            <button type="button" className="w-14 shrink-0" aria-label={t("scoreSplit.enlarge", { number: index + 1 })} onClick={() => onEnlarge(index)}>
                <img src={page.thumb} alt="" className="w-full rounded border bg-white" />
            </button>
            <div className="space-y-1">
                <span className="text-muted-foreground">{t("scoreSplit.page", { number: index + 1 })}</span>
                <div className="flex gap-1">{children}</div>
            </div>
        </li>
    )
}

const TileButton = ({ label, onClick, children }: { label: string; onClick: () => void; children: ReactNode }) => (
    <Button variant="outline" size="icon-lg" aria-label={label} title={label} onClick={onClick}>{children}</Button>
)
