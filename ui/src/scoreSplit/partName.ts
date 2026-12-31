// Finds names of parts ("2nd Clarinet in Bb", "1. Flügelhorn") in what stands at the top of a page.

/** Same letters for spellings and reading errors that mean the same. */
const fold = (text: string) =>
    text
        .toLowerCase()
        .normalize("NFD")
        .replace(/[\u0300-\u036f]/g, "")
        .replace(/ß/g, "ss")
        // "rn" is often read as "m"; folding both the same way finds "Hom".
        .replace(/rn/g, "m")

interface Instrument {
    id: string
    /** German name, with an irregular plural, for finding the section. */
    german: string
    names: string[]
}

/** In order of precedence: a bass clarinet is a clarinet, a tenor horn is not a horn. */
const INSTRUMENTS: Instrument[] = [
    ["score", "Direktion", "direktion partitur score conductor dirigent"],
    ["piccolo", "Piccolo", "piccolo pikkolo"],
    ["saxophone", "Saxophon Saxophone", "saxophon saxophone saxofon sax"],
    ["clarinet", "Klarinette", "klarinette klarinetten clarinet clarinette clarinetto"],
    ["flute", "Flöte", "flöte flöten querflöte flute flauto"],
    ["oboe", "Oboe", "oboe hautbois"],
    ["englishhorn", "Englischhorn", "englischhorn"],
    ["bassoon", "Fagott", "fagott bassoon basson fagotto"],
    ["flugelhorn", "Flügelhorn", "flügelhorn flugelhorn bugle"],
    ["trumpet", "Trompete", "trompete trompeten trumpet trompette tromba"],
    ["cornet", "Kornett", "kornett cornet"],
    ["trombone", "Posaune", "posaune posaunen trombone"],
    ["tenorhorn", "Tenorhorn", "tenorhorn"],
    ["euphonium", "Euphonium", "euphonium eufonium"],
    ["baritone", "Bariton", "bariton baritone barytone"],
    ["horn", "Horn", "horn hörner waldhorn corno cor"],
    ["timpani", "Pauken", "pauken pauke timpani timbales"],
    ["drums", "Schlagzeug", "schlagzeug drums drumset schlagwerk percussion perkussion"],
    ["snare", "Kleine Trommel Schlagzeug", "snare"],
    ["drum", "Trommel Schlagzeug", "trommel drum"],
    ["cymbals", "Becken Schlagzeug", "becken cymbals cymbal"],
    ["mallets", "Glockenspiel Schlagzeug", "glockenspiel xylophon xylophone mallets vibraphon marimba lyra"],
    ["cello", "Violoncello", "violoncello cello"],
    ["violin", "Violine", "violine violin"],
    ["guitar", "Gitarre", "gitarre guitar"],
    ["piano", "Klavier", "klavier piano keyboard"],
    ["tuba", "Tuba Tuben", "tuba basstuba sousaphon helikon"],
    ["bass", "Bass", "bass kontrabass basses bässe"],
].map(([id, german, names]) => ({ id, german, names: names.split(" ").map(fold) }))

/** Words that tell instruments of a family apart. */
const KINDS: Record<string, string> = {
    sopran: "soprano", soprano: "soprano", alt: "alto", alto: "alto", tenor: "tenor", bariton: "baritone", baritone: "baritone", bass: "bass",
}

const distance = (a: string, b: string): number => {
    let row = Array.from({ length: b.length + 1 }, (_, i) => i)
    for (let i = 1; i <= a.length; i++) {
        const next = [i]
        for (let j = 1; j <= b.length; j++) next[j] = Math.min(row[j] + 1, next[j - 1] + 1, row[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1))
        row = next
    }
    return row[b.length]
}

/** How many misread letters a word may have. */
const tolerance = (name: string) => (name.length >= 9 ? 2 : name.length >= 6 ? 1 : 0)

/** "bassklarinette" also contains the name of an instrument, at its end. */
const isNameOf = (word: string, name: string) =>
    distance(word, name) <= tolerance(name) || (name.length >= 5 && word.length > name.length && word.endsWith(name))

const wordsOf = (text: string) => fold(text).split(/[^a-z0-9]+/).filter(Boolean)

const instrumentIn = (words: string[]) => INSTRUMENTS.find(({ names }) => words.some((word) => names.some((name) => isNameOf(word, name))))

const NUMBER_WORDS: Record<string, string> = { erste: "1", erster: "1", erstes: "1", first: "1", zweite: "2", zweiter: "2", zweites: "2", second: "2", dritte: "3", drittes: "3", third: "3", vierte: "4", fourth: "4", solo: "solo" }
const ROMANS: Record<string, string> = { I: "1", II: "2", III: "3", IV: "4" }

const numberIn = (text: string) => {
    const digits = text.match(/\d/g) ?? []
    const romans = (text.match(/\b(?:I{1,3}|IV)\b/g) ?? []).map((roman) => ROMANS[roman])
    const words = fold(text).split(/[^a-z]+/).map((word) => NUMBER_WORDS[word]).filter(Boolean)
    return [...new Set([...digits, ...romans, ...words])].sort().join("+")
}

const pitchIn = (text: string) => {
    const pitch = /(?:^|[\s(-])(B[b♭]?|E[sb♭]|As|Ab|A♭|F|C)(?=$|[\s),.-])/.exec(text)?.[1]
    if (!pitch) return ""
    return pitch.startsWith("E") ? "es" : pitch.startsWith("A") ? "as" : pitch[0].toLowerCase()
}

export interface PartName {
    /** As printed, without page numbers. */
    name: string
    instrument: string
    /** German name of the instrument. */
    german: string
    number: string
    kind: string
    pitch: string
}

/** "2nd Clarinet - page 3" → "2nd Clarinet". */
const withoutPageNumber = (text: string) =>
    text
        .replace(/[\s,;–—-]*\b(?:page|pag\.?|seite|p\.|s\.)\s*\d+\s*$/i, "")
        .replace(/\s*[-–—]\s*\d+\s*[-–—]?\s*$/, "")
        .replace(/^\s*[-–—]\s*\d+\s*[-–—]\s*/, "")
        .replace(/^[^\p{L}\p{N}(]+|[^\p{L}\p{N}).♭]+$/gu, "")
        .replace(/\s+/g, " ")
        .trim()

/** Mistakes that are easy to tell: "2, Flöte" and "Eh Saxophone". */
const withoutMisreadings = (text: string) => text.replace(/^(\d),(?=\s)/, "$1.").replace(/\bEh\b/g, "Eb")

/** Reads a short text as the name of a part; undefined if no instrument is in it. */
export const parsePartName = (text: string): PartName | undefined => {
    const name = withoutMisreadings(withoutPageNumber(text))
    const words = wordsOf(name)
    if (words.length === 0 || words.length > 8 || name.length > 50) return undefined
    const instrument = instrumentIn(words)
    if (!instrument) return undefined
    // "Tenorhorn" is a name of its own, "Tenorsaxophon" a kind of saxophone.
    const others = words.filter((word) => !instrument.names.some((own) => distance(word, own) <= tolerance(own)))
    const kinds = Object.keys(KINDS).filter((kind) => others.some((word) => word === kind || (word.startsWith(kind) && word.length > kind.length + 2)))
    return {
        name,
        instrument: instrument.id,
        german: instrument.german,
        number: numberIn(name),
        kind: [...new Set(kinds.map((kind) => KINDS[kind]))].join("+"),
        pitch: pitchIn(name),
    }
}

/** Whether two pages name the same part, even if it is written a bit differently. */
export const isSamePart = (a: PartName, b: PartName) =>
    a.instrument === b.instrument && a.number === b.number && a.kind === b.kind && (a.pitch === b.pitch || !a.pitch || !b.pitch)
