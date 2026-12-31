import { isSamePart, parsePartName, type PartName } from "./partName"

/** A word on a page. Places and sizes are parts of the page width and height. */
export interface Word {
    text: string
    x: number
    y: number
    width: number
    height: number
}

/** What was found on a page. */
export interface PageText {
    /** Words at the top of the page. */
    words: Word[]
    blank: boolean
}

/** Text without wide gaps; the name of the part and the title stand side by side on many sheets. */
export interface Segment {
    text: string
    x: number
    y: number
    width: number
    height: number
}

/** A gap this many letter heights wide separates two texts. */
const GAP = 1.6
/** Page height divided by page width of common paper, to compare heights with widths. */
const PAPER = 1.41

export const segmentsOf = (words: Word[]): Segment[] => {
    const lines: Word[][] = []
    for (const word of [...words].sort((a, b) => a.y - b.y)) {
        const middle = word.y + word.height / 2
        const line = lines.find(([first]) => middle > first.y && middle < first.y + first.height)
        if (line) line.push(word)
        else lines.push([word])
    }
    const segments: Segment[] = []
    for (const line of lines) {
        line.sort((a, b) => a.x - b.x)
        let end = -Infinity
        for (const word of line) {
            const current = segments[segments.length - 1]
            if (word.x - end < word.height * PAPER * GAP) {
                current.text += ` ${word.text}`
                current.width = word.x + word.width - current.x
                current.height = Math.max(current.height, word.height)
            } else segments.push({ ...word })
            end = word.x + word.width
        }
    }
    return segments
}

const SEARCHED_HEIGHT = 0.25

/** The better a text looks like a heading for a player, the higher. */
const rate = ({ text, x, y }: Segment, { number, pitch }: PartName) =>
    (x < 0.35 ? 1 : 0) - 4 * y - 0.15 * text.split(" ").length + (number ? 0.4 : 0) + (pitch ? 0.2 : 0)

const bestName = (segments: Segment[]): PartName | undefined => {
    let best: PartName | undefined
    let highest = -Infinity
    for (const segment of segments) {
        const part = segment.y <= SEARCHED_HEIGHT ? parsePartName(segment.text) : undefined
        if (!part || rate(segment, part) <= highest) continue
        best = part
        highest = rate(segment, part)
    }
    return best
}

const letters = (text: string) => text.toLowerCase().replace(/[^\p{L}]/gu, "")

/** Texts on most pages belong to the piece: "Trumpet Voluntary" is a title, not a part. */
const commonTexts = (pages: Segment[][]): Set<string> => {
    const counts = new Map<string, number>()
    for (const page of pages) for (const text of new Set(page.map((s) => letters(s.text)))) counts.set(text, (counts.get(text) ?? 0) + 1)
    const used = pages.filter((page) => page.length > 0).length
    return new Set([...counts].filter(([, count]) => count >= 3 && count >= used * 0.6).map(([text]) => text))
}

/** The part each page names, if any. */
export const namesOf = (pages: PageText[]): (PartName | undefined)[] => {
    const segments = pages.map((page) => (page.blank ? [] : segmentsOf(page.words)))
    const common = commonTexts(segments)
    const names = segments.map((page) => bestName(page.filter((s) => !common.has(letters(s.text)))))
    // Many copies of a single part: then the text on all pages is the name.
    return names.some(Boolean) ? names : segments.map(bestName)
}

/** A page of the collection and what becomes of it. */
export interface SplitPage {
    /** Here a new part begins. */
    starts: boolean
    /** Left out, like blank backs. */
    skipped: boolean
    /** Name of the part that begins here, and the section it belongs to. */
    name: string
    sectionId: string
}

export type GuessSection = (part: PartName) => string | undefined

/** Suggests which pages belong together. Pages without a name go on with the part before. */
export const suggestParts = (pages: PageText[], guessSection: GuessSection): SplitPage[] => {
    const names = namesOf(pages)
    let current: PartName | undefined
    return withFirstStart(
        pages.map((page, i): SplitPage => {
            const part = names[i]
            const starts = !!part && !(current && isSamePart(current, part))
            if (part && starts) current = part
            return { starts, skipped: page.blank, name: part?.name ?? "", sectionId: (part && guessSection(part)) ?? "" }
        }),
    )
}

/** The first page that is kept always begins a part. */
export const withFirstStart = (pages: SplitPage[]): SplitPage[] => {
    const first = pages.findIndex((page) => !page.skipped)
    return pages.map((page, i) => (i === first && !page.starts ? { ...page, starts: true } : page))
}

export interface SplitPart {
    /** Page that carries the name, from 0. */
    start: number
    name: string
    sectionId: string
    /** Pages from 0. */
    pages: number[]
}

export const partsOf = (pages: SplitPage[]): SplitPart[] => {
    const parts: SplitPart[] = []
    pages.forEach((page, i) => {
        if (page.skipped) return
        if (page.starts || parts.length === 0) parts.push({ start: i, name: page.name, sectionId: page.sectionId, pages: [] })
        parts[parts.length - 1].pages.push(i)
    })
    return parts
}

/** Leaves a page out or takes it back in. A part goes on with its next page. */
export const toggleSkipped = (pages: SplitPage[], index: number): SplitPage[] => {
    const page = pages[index]
    const next = pages.map((p, i) => (i === index ? { ...p, skipped: !p.skipped } : p))
    const heir = pages.findIndex((p, i) => i > index && !p.skipped)
    if (!page.skipped && page.starts && heir > 0 && !pages[heir].starts) {
        next[index] = { ...next[index], starts: false }
        next[heir] = { ...next[heir], starts: true, name: page.name, sectionId: page.sectionId }
    }
    return withFirstStart(next)
}

export const toggleStart = (pages: SplitPage[], index: number): SplitPage[] =>
    withFirstStart(pages.map((p, i) => (i === index ? { ...p, starts: !p.starts } : p)))
