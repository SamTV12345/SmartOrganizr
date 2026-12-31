import { parsePartName } from "@/src/scoreSplit/partName"
import type { TextLine } from "./readText"

/** What is printed at the top of a piece. Missing parts are empty. */
export interface TitlePage {
    title: string
    composer: string
    arranger: string
    /** Other lines there, like "Polka" or the name of the part. */
    notes: string[]
}

const ARRANGER = /^(?:arr(?:angiert|anged|angement)?|bearb(?:eitet|eitung)?|satz|instrumentation|instr|setting)\b[.:]*\s*(?:von|by|:)?\s*/i
const COMPOSER = /^(?:musik|music|komponist(?:in)?|kompon(?:iert|ist)|composer|composed|melodie|von|by)\b[.:]*\s*(?:und text|and lyrics)?\s*(?:von|by|:)?\s*/i
/** Imprints and copyright notes are not about the piece. */
const IMPRINT = /©|\(c\)|copyright|verlag|musikverlag|edition|publish|all rights|alle rechte|gema|www\.|https?:|@|\bisbn\b|\bismn\b|gmbh/i

/** Headings stand in the upper part, also if the photo shows some of the table. */
const LOWEST = 0.45
const MIN_CONFIDENCE = 0.5

const tidy = (text: string) =>
    text
        .replace(/\s*\([^)]*\d[^)]*\)/g, "") // years of birth and death
        .replace(/^[^\p{L}\p{N}„"'(]+|[^\p{L}\p{N}.!?"“')]+$/gu, "")
        .replace(/\s+/g, " ")
        .trim()

/** Two to five words, each with a capital letter except for "von" and the like. */
const isPersonName = (text: string) => {
    const words = tidy(text).split(" ")
    const small = /^(?:von|van|de|der|den|di|da|del|zu|und|and|&|\/)$/
    return words.length >= 2 && words.length <= 6 && words.every((word) => small.test(word) || /^\p{Lu}[\p{L}.'’-]*$/u.test(word))
}

/** "Carl Teike, arr. Hans Müller" stands in one line on some sheets. */
const splitCredits = (line: TextLine): TextLine[] => {
    const at = line.text.search(/(?:^|[\s,;/(–-])(?:arr|bearb)[.:]/i)
    if (at <= 2) return [line]
    return [line.text.slice(0, at), line.text.slice(at).replace(/^[\s,;/(–-]+/, "")].map((text) => ({ ...line, text }))
}

/** The largest line, with another one below if the title needs two. */
const findTitle = (lines: TextLine[]): TextLine[] => {
    const largest = lines.reduce<TextLine | undefined>((best, line) => (!best || line.height > best.height * 1.05 ? line : best), undefined)
    if (!largest) return []
    const isPart = (line: TextLine) => {
        const [upper, lower] = line.y < largest.y ? [line, largest] : [largest, line]
        return line.height > largest.height * 0.85 && lower.y - (upper.y + upper.height) < largest.height * 0.9
    }
    return lines.filter((line) => line === largest || isPart(line))
}

export const readTitlePage = (all: TextLine[]): TitlePage => {
    const lines = all
        .filter((line) => line.confidence >= MIN_CONFIDENCE && line.y < LOWEST && (line.text.match(/\p{L}/gu)?.length ?? 0) >= 3 && !IMPRINT.test(line.text))
        .flatMap(splitCredits)
    const isCredit = (line: TextLine) => ARRANGER.test(line.text) || COMPOSER.test(line.text)
    const title = findTitle(lines.filter((line) => !isCredit(line)))
    const rest = lines.filter((line) => !title.includes(line))

    const arranger = rest.find((line) => ARRANGER.test(line.text))
    const names = rest.filter((line) => line !== arranger && !ARRANGER.test(line.text) && !parsePartName(line.text))
    const composer =
        names.find((line) => COMPOSER.test(line.text) && isPersonName(line.text.replace(COMPOSER, ""))) ??
        // Composers stand on the right by custom; elsewhere it could be a subtitle.
        names.find((line) => line.x + line.width / 2 > 0.55 && isPersonName(line.text))
    return {
        title: tidy(title.map((line) => line.text).join(" ")),
        composer: composer ? tidy(composer.text.replace(COMPOSER, "")) : "",
        arranger: arranger ? tidy(arranger.text.replace(ARRANGER, "")) : "",
        notes: rest.filter((line) => line !== composer && line !== arranger).map((line) => tidy(line.text)).filter(Boolean).slice(0, 4),
    }
}
