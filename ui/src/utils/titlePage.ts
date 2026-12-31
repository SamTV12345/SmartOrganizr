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

/** What stands before the name of an arranger, in any inflection: "arr.", "Arrangeur:", "bearbeitet von". */
const ARRANGER = /^\(?\s*(?:arr\p{L}*|bearb\p{L}*|satz|setting|instr\p{L}*|orchestrat\p{L}*|orchestriert|einger\p{L}*|einricht\p{L}*|transkri\p{L}*|transcri\p{L}*|blasmusik(?:satz|fassung|bearbeitung)|blasorchester(?:satz|fassung|bearbeitung))(?!\p{L})[.:]*\s*(?:f(?:ü|u)r (?:blasorchester|blaskapelle|blasmusik)\s*)?(?:von|v\.|by|durch|:|-)?\s*/iu
const COMPOSER = /^\(?\s*(?:musik|music|komponist(?:in)?|kompon(?:iert|ist)|komposition|composer|composed|comp\.|komp\.|melodie|von|by)(?!\p{L})[.:]*\s*(?:und text|and lyrics)?\s*(?:von|by|:)?\s*/iu
/** One person did both: "Musik und Arrangement: Peter Schad". */
const BOTH = /^\(?\s*(?:musik|music|komp\p{L}*|comp\p{L}*)\.?\s*(?:und|and|u\.|&|\+|\/)\s*(?:arr\p{L}*|bearb\p{L}*|satz)(?!\p{L})[.:]*\s*(?:von|by|:)?\s*/iu
/** Imprints and copyright notes are not about the piece. */
const IMPRINT = /©|\(c\)|copyright|verlag|musikverlag|edition|publish|all rights|alle rechte|gema|www\.|https?:|@|\bisbn\b|\bismn\b|gmbh/i

/** What tells the player something: "12 Play Solo", "ppp Play only if no synthesizer", "Tempo I". */
const INSTRUCTION =
    /^\s*(?:\d+\s+)?(?:[pmf]{1,4}\s+)?(?:play|solo|soli|tutti|tacet|only|with(?:out)?\s+mute|(?:con|senza)\s+sord\p{L}*|mit\s+dämpfer|ohne\s+dämpfer|div(?:isi)?|unis(?:ono)?|a\s*2|cue|stichnoten?|opt(?:ional)?|rit(?:ardando|enuto)?|rall(?:entando)?|accel(?:erando)?|cresc(?:endo)?|decresc(?:endo)?|dim(?:inuendo)?|a\s+tempo|tempo\s+(?:i|primo)|d\.\s*[cs]\.|da\s+capo|dal\s+segno|fine|coda|to\s+coda)(?![\p{L}])/iu
const TELLS_WHEN_TO_PLAY = /\b(?:play (?:only|solo|if|cues?|\d)|only if|nur (?:wenn|spielen)|cues?|stichnoten)\b/i
const isInstruction = (text: string) => {
    if (!INSTRUCTION.test(text) && !TELLS_WHEN_TO_PLAY.test(text)) return false
    // "Tutti Frutti" and "Solo für Anna" are titles; a bar number or a dynamic in front is not.
    return /^\s*(?:\d+|[pmf]{1,4})\s/i.test(text) || TELLS_WHEN_TO_PLAY.test(text) || text.trim().split(/\s+/).length === 1
}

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
    if (BOTH.test(line.text)) return [line]
    const at = line.text.search(/[\s,;/(–-](?:arr|bearb)(?:[.:]|\p{L}*\s*(?::|von\s|by\s))/iu)
    if (at <= 2 || ARRANGER.test(line.text)) return [line]
    return [line.text.slice(0, at), line.text.slice(at).replace(/^[\s,;/(–-]+/, "")].map((text) => ({ ...line, text }))
}

/** "Arrangement:" with the name in the line below. */
const joinLabels = (lines: TextLine[]): TextLine[] => {
    const joined: TextLine[] = []
    for (const line of lines) {
        const label = joined.at(-1)
        if (label && ARRANGER.test(label.text) && !tidy(label.text.replace(ARRANGER, "")) && isPersonName(line.text)) {
            joined[joined.length - 1] = { ...label, text: `${label.text} ${line.text}` }
        } else joined.push(line)
    }
    return joined
}

/** Behind this height below the first line the music has started. */
const HEADING_FADES = 0.12
/** A gap as high as a staff, in parts of the photo. */
const STAFF_GAP = 0.05

/**
 * The largest line, with another one below if the title needs two. Size alone is not enough:
 * a bar number in a frame makes a line high as well, so lines count less the further down they are.
 */
const findTitle = (lines: TextLine[]): TextLine[] => {
    const top = Math.min(...lines.map((line) => line.y))
    const weight = (line: TextLine) => line.height * Math.exp(-(line.y - top) / HEADING_FADES)
    const largest = lines.reduce<TextLine | undefined>((best, line) => (!best || weight(line) > weight(best) * 1.05 ? line : best), undefined)
    if (!largest) return []
    const isPart = (line: TextLine) => {
        const [upper, lower] = line.y < largest.y ? [line, largest] : [largest, line]
        return line.height > largest.height * 0.85 && lower.y - (upper.y + upper.height) < largest.height * 0.9
    }
    return lines.filter((line) => line === largest || isPart(line))
}

export const readTitlePage = (all: TextLine[]): TitlePage => {
    const lines = joinLabels(
        all
            .filter((line) => line.confidence >= MIN_CONFIDENCE && line.y < LOWEST && (line.text.match(/\p{L}/gu)?.length ?? 0) >= 3 && !IMPRINT.test(line.text))
            .flatMap(splitCredits),
    )
        .filter((line) => !isInstruction(line.text))
    const isCredit = (line: TextLine) => ARRANGER.test(line.text) || COMPOSER.test(line.text)
    const title = findTitle(lines.filter((line) => !isCredit(line)))
    const rest = lines.filter((line) => !title.includes(line))

    const both = rest.find((line) => BOTH.test(line.text))
    const arranger = both ?? rest.find((line) => ARRANGER.test(line.text))
    const names = rest.filter((line) => line !== arranger && !ARRANGER.test(line.text) && !parsePartName(line.text))
    const composer =
        both ??
        names.find((line) => COMPOSER.test(line.text) && isPersonName(line.text.replace(COMPOSER, ""))) ??
        // Composers stand on the right by custom; elsewhere it could be a subtitle.
        names.find((line) => line.x + line.width / 2 > 0.55 && isPersonName(line.text))
    // Below the names the music starts; what stands there is no description.
    const known = [...title, composer, arranger].filter((line) => line !== undefined)
    const end = Math.max(...known.map((line) => line.y + line.height)) + STAFF_GAP
    const nameIn = (line: TextLine | undefined, label: RegExp) => (line ? tidy(line.text.replace(both ? BOTH : label, "")).replace(/^([^(]*)\)$/, "$1") : "")
    return {
        title: tidy(title.map((line) => line.text).join(" ")),
        composer: nameIn(composer, COMPOSER),
        arranger: nameIn(arranger, ARRANGER),
        notes: rest.filter((line) => line !== composer && line !== arranger && line.y < end).map((line) => tidy(line.text)).filter(Boolean).slice(0, 4),
    }
}
