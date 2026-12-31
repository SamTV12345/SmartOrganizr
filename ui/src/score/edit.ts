import { child, numberOf, parseMusicXml, readScore, textOf, type Score, type ScoreNote } from "./scoreNotes"

/**
 * Corrections of read notes. They follow what is printed: a sign counts until the end of the
 * measure and lengths may add up to the wrong sum until the next note is corrected as well.
 */

export type Kind = 1 | 2 | 4 | 8 | 16 | 32
export type Sign = "flat" | "natural" | "sharp" | null

export type Edit =
    /** Steps on the staff, up or down. */
    | { type: "move"; steps: number }
    | { type: "sign"; sign: Sign }
    | { type: "length"; kind: Kind; dotted: boolean }
    | { type: "rest" }
    | { type: "tie" }
    | { type: "insert" }
    | { type: "delete" }
    /** The key from this note's measure (or the last change before it) on. */
    | { type: "key"; fifths: number }

export const KINDS: Kind[] = [1, 2, 4, 8, 16, 32]
const TYPES: Record<Kind, string> = { 1: "whole", 2: "half", 4: "quarter", 8: "eighth", 16: "16th", 32: "32nd" }
const SIGN_ALTERS: Record<string, number> = { "flat-flat": -2, flat: -1, natural: 0, sharp: 1, "double-sharp": 2 }
const STEPS = "CDEFGAB"

/** Order of the elements in a note, as MusicXML wants it. */
const ORDER = ["grace", "chord", "pitch", "rest", "duration", "tie", "voice", "type", "dot", "accidental", "time-modification", "stem", "notehead", "staff", "beam", "notations"]

const create = (parent: Element, tag: string, text?: string, attributes: Record<string, string> = {}) => {
    const element = parent.ownerDocument.createElement(tag)
    if (text !== undefined) element.textContent = text
    Object.entries(attributes).forEach(([name, value]) => element.setAttribute(name, value))
    return element
}

/** Adds an element to a note at its place. */
const put = (note: Element, element: Element) => {
    const place = ORDER.indexOf(element.tagName)
    const next = Array.from(note.children).find((c) => ORDER.indexOf(c.tagName) > place)
    note.insertBefore(element, next ?? null)
}

const removeAll = (parent: Element, ...tags: string[]) => {
    Array.from(parent.children).forEach((c) => tags.includes(c.tagName) && c.remove())
}

const dropEmptyNotations = (note: Element) => {
    const notations = child(note, "notations")
    if (notations && notations.children.length === 0) notations.remove()
}

const addNotation = (note: Element, tag: string, attributes: Record<string, string>) => {
    if (!child(note, "notations")) put(note, create(note, "notations"))
    child(note, "notations")!.append(create(note, tag, undefined, attributes))
}

const marks = (note: Element, tag: string, type: string) =>
    Array.from(child(note, "notations")?.children ?? []).filter((c) => c.tagName === tag && c.getAttribute("type") === type)

const keyAlter = (step: string, key: number) => {
    if (key > 0) return "FCGDAEB".slice(0, key).includes(step) ? 1 : 0
    return key < 0 && "BEADGCF".slice(0, -key).includes(step) ? -1 : 0
}

const setAlter = (note: Element, alter: number) => {
    const pitch = child(note, "pitch")!
    removeAll(pitch, "alter")
    if (alter !== 0) pitch.insertBefore(create(pitch, "alter", String(alter)), child(pitch, "octave") ?? null)
}

/** The notes played together with this one, itself included, in the order of the file. */
const chordOf = (score: Score, note: ScoreNote): ScoreNote[] => {
    let first = note.index
    while (score.notes[first].chord) first--
    let end = first + 1
    while (score.notes[end]?.chord) end++
    return score.notes.slice(first, end)
}

/** The next (1) or previous (-1) note or chord of the same voice. */
const neighbor = (score: Score, note: ScoreNote, direction: 1 | -1): ScoreNote | undefined => {
    const chord = chordOf(score, note)
    let index = direction > 0 ? chord[chord.length - 1].index + 1 : chord[0].index - 1
    for (; score.notes[index]?.part === note.part; index += direction) {
        const other = score.notes[index]
        if (other.voice === note.voice && !other.chord && !other.grace) return other
    }
    return undefined
}

const samePitch = (a: ScoreNote, b: ScoreNote) => !a.rest && !b.rest && a.step === b.step && a.octave === b.octave

/** The note a tie would go to. */
export const tieTarget = (score: Score, note: ScoreNote): ScoreNote | undefined => {
    const next = neighbor(score, note, 1)
    return next && chordOf(score, next).find((other) => samePitch(note, other))
}

export const isTied = (note: ScoreNote) => marks(note.element, "tied", "start").length > 0

const removeTie = (note: Element, type: "start" | "stop") => {
    Array.from(note.children).forEach((c) => c.tagName === "tie" && c.getAttribute("type") === type && c.remove())
    marks(note, "tied", type).forEach((mark) => mark.remove())
    dropEmptyNotations(note)
}

/** Unties a note from both neighbors. */
const untie = (score: Score, note: ScoreNote) => {
    const next = tieTarget(score, note)
    if (isTied(note) && next) removeTie(next.element, "stop")
    const previous = neighbor(score, note, -1)
    const from = previous && chordOf(score, previous).find((other) => samePitch(note, other))
    if (from && isTied(from)) removeTie(from.element, "start")
    removeTie(note.element, "start")
    removeTie(note.element, "stop")
}

/** Works out from the printed signs how the notes of a measure sound. */
const applySigns = (score: Score, part: number, measure: number) => {
    const { key } = score.parts[part][measure]
    const valid = new Map<string, number>()
    const inMeasure = score.notes.filter((n) => n.part === part && n.measure === measure && !n.rest)
    inMeasure.sort((a, b) => a.start - b.start || Number(b.grace) - Number(a.grace))
    for (const note of inMeasure) {
        const height = note.step + note.octave
        const sign = SIGN_ALTERS[textOf(note.element, "accidental")]
        const before = marks(note.element, "tied", "stop").length > 0 ? neighbor(score, note, -1) : undefined
        const tied = before && chordOf(score, before).find((other) => samePitch(note, other))
        if (tied && sign === undefined) {
            setAlter(note.element, numberOf(child(tied.element, "pitch"), "alter"))
            continue
        }
        const alter = sign ?? valid.get(height) ?? keyAlter(note.step, key)
        setAlter(note.element, alter)
        valid.set(height, alter)
    }
}

const kindOf = (note: Element): Kind | undefined => KINDS.find((kind) => TYPES[kind] === textOf(note, "type"))

type Beamed = { element: Element; levels: number }

/** Kind of the beam at a level, or nothing. The first level decides who belongs together. */
const beamAt = (group: Beamed[], i: number, level: number): string | undefined => {
    const has = (k: number, wanted: number) => (group[k]?.levels ?? 0) >= wanted
    if (!has(i, level)) return undefined
    if (has(i - 1, level)) return has(i + 1, level) ? "continue" : "end"
    if (has(i + 1, level)) return "begin"
    if (has(i - 1, 1)) return "backward hook"
    return has(i + 1, 1) ? "forward hook" : undefined
}

/** Joins short notes within a beat with beams again. */
const applyBeams = (score: Score, part: number, measure: number) => {
    const { beats, beatType } = score.parts[part][measure]
    const beat = beatType === 8 && beats % 3 === 0 ? 3 / 8 : 1 / 4
    const notes = score.notes.filter((n) => n.part === part && n.measure === measure && !n.grace)
    const groups = new Map<string, Beamed[]>()
    for (const { element, chord, rest, voice, start } of notes) {
        removeAll(element, "beam")
        if (chord) continue
        const levels = rest ? 0 : Math.log2(kindOf(element) ?? 4) - 2
        const group = `${voice}/${Math.floor(start / beat + 1e-6)}`
        groups.set(group, [...(groups.get(group) ?? []), { element, levels }])
    }
    for (const group of groups.values()) {
        for (const level of [1, 2, 3]) {
            group.forEach(({ element }, i) => {
                const kind = beamAt(group, i, level)
                if (kind) put(element, create(element, "beam", kind, { number: String(level) }))
            })
        }
    }
}

const divisionsAt = (score: Score, note: ScoreNote) => {
    let divisions = 1
    for (const measure of score.parts[note.part].slice(0, note.measure + 1)) {
        for (const attributes of measure.element.querySelectorAll("attributes")) divisions = numberOf(attributes, "divisions", divisions)
    }
    return divisions
}

/** Makes the counting units of a part finer, so that shorter notes can be written. */
const refine = (score: Score, note: ScoreNote, factor: number) => {
    const part = score.parts[note.part][0].element.parentElement!
    part.querySelectorAll("duration, divisions").forEach((e) => (e.textContent = String(Number(e.textContent) * factor)))
}

/** What follows in other voices starts from the end of this one. */
const shiftBackup = (note: Element, change: number) => {
    let next = note.nextElementSibling
    while (next && next.tagName !== "backup") next = next.nextElementSibling
    const duration = next && child(next, "duration")
    if (duration) duration.textContent = String(Math.max(0, Number(duration.textContent) + change))
}

const setLength = (score: Score, note: ScoreNote, kind: Kind, dotted: boolean) => {
    const chord = chordOf(score, note)
    const ratio = child(note.element, "time-modification")
    const quarters = ((4 / kind) * (dotted ? 1.5 : 1) * numberOf(ratio, "normal-notes", 1)) / numberOf(ratio, "actual-notes", 1)
    const isWhole = (n: number) => Math.abs(n - Math.round(n)) < 1e-6
    let factor = 1
    while (!isWhole(quarters * divisionsAt(score, note) * factor)) factor++
    if (factor > 1) refine(score, note, factor)
    const duration = Math.round(quarters * divisionsAt(score, note))
    const change = duration - numberOf(chord[0].element, "duration")
    for (const { element, grace } of chord) {
        removeAll(element, "type", "dot")
        put(element, create(element, "type", TYPES[kind]))
        if (dotted) put(element, create(element, "dot"))
        if (grace) continue
        removeAll(element, "duration")
        put(element, create(element, "duration", String(duration)))
        child(element, "rest")?.removeAttribute("measure")
    }
    if (!note.grace) shiftBackup(chord[chord.length - 1].element, change)
}

/** Slurs and tuplet brackets of a note that goes away end or begin at its neighbor. */
const handOver = (score: Score, note: ScoreNote, tags = ["slur", "tuplet"]) => {
    for (const tag of tags) {
        for (const [type, direction] of [["start", 1], ["stop", -1]] as const) {
            const other = neighbor(score, note, direction)
            for (const mark of marks(note.element, tag, type)) {
                mark.remove()
                const opposite = other && marks(other.element, tag, type === "start" ? "stop" : "start")[0]
                if (opposite) opposite.remove()
                else if (other && (tag === "slur" || child(other.element, "time-modification"))) {
                    addNotation(other.element, tag, tag === "slur" ? { type, number: "1" } : { type })
                }
                if (other) dropEmptyNotations(other.element)
            }
        }
    }
}

const toRest = (score: Score, note: ScoreNote) => {
    const [first, ...others] = chordOf(score, note)
    for (const member of [first, ...others]) untie(score, member)
    others.forEach((other) => other.element.remove())
    const { element } = first
    removeAll(element, "pitch", "accidental", "stem")
    handOver(score, first, ["slur"])
    child(element, "notations")?.querySelectorAll("articulations, ornaments").forEach((e) => e.remove())
    dropEmptyNotations(element)
    put(element, create(element, "rest"))
}

/** A rest becomes a note at the height of its neighbor, or in the middle of the staff. */
const toNote = (score: Score, note: ScoreNote) => {
    const model = [neighbor(score, note, -1), neighbor(score, note, 1)].find((n) => n && !n.rest)
    const clefs = Array.from(score.document.querySelectorAll("part")[note.part].querySelectorAll("clef > sign"))
    const middle = clefs[0]?.textContent === "F" ? { step: "D", octave: 3 } : { step: "B", octave: 4 }
    const { step, octave } = model ?? middle
    const { element } = note
    if (!kindOf(element)) {
        const { nominal } = score.parts[note.part][note.measure]
        const kind = KINDS.find((k) => 1 / k <= nominal) ?? 4
        setLength(score, note, kind, Math.abs(1.5 / kind - nominal) < 1e-6)
    }
    removeAll(element, "rest")
    const pitch = create(element, "pitch")
    pitch.append(create(pitch, "step", step), create(pitch, "octave", String(octave)))
    put(element, pitch)
}

const move = (score: Score, note: ScoreNote, steps: number) => {
    untie(score, note)
    const height = note.octave * 7 + STEPS.indexOf(note.step) + steps
    const pitch = child(note.element, "pitch")!
    child(pitch, "step")!.textContent = STEPS[((height % 7) + 7) % 7]
    child(pitch, "octave")!.textContent = String(Math.min(9, Math.max(0, Math.floor(height / 7))))
}

const insertAfter = (score: Score, note: ScoreNote) => {
    if (!kindOf(note.element)) return // a rest for the whole measure leaves no room
    const chord = chordOf(score, note)
    const copy = note.element.cloneNode(true) as Element
    removeAll(copy, "chord", "tie", "accidental", "notations", "beam")
    const last = chord[chord.length - 1].element
    last.after(copy)
    // A bracket over a tuplet also covers the new note.
    for (const mark of marks(chord[0].element, "tuplet", "stop")) {
        mark.remove()
        dropEmptyNotations(chord[0].element)
        addNotation(copy, "tuplet", { type: "stop" })
    }
    const next = tieTarget(score, note)
    if (isTied(note) && next) {
        removeTie(note.element, "start")
        removeTie(next.element, "stop")
    }
    shiftBackup(copy, numberOf(copy, "duration"))
}

const remove = (score: Score, note: ScoreNote) => {
    untie(score, note)
    const chord = chordOf(score, note)
    if (chord.length > 1) {
        // Stem, beams and signs of the chord hang on its first note.
        if (note.index === chord[0].index) {
            const next = chord[1].element
            removeAll(note.element, "pitch", "accidental")
            for (const tag of ["pitch", "accidental"]) {
                const taken = child(next, tag)
                if (taken) put(note.element, taken)
            }
            next.remove()
        } else {
            note.element.remove()
        }
        return
    }
    handOver(score, note)
    const measure = note.element.parentElement!
    shiftBackup(note.element, -numberOf(note.element, "duration"))
    if (measure.querySelectorAll("note").length > 1) {
        note.element.remove()
        return
    }
    const rest = create(measure, "note")
    rest.append(
        create(rest, "rest", undefined, { measure: "yes" }),
        create(rest, "duration", String(Math.round(score.parts[note.part][note.measure].nominal * 4 * divisionsAt(score, note)))),
        create(rest, "voice", note.voice),
    )
    note.element.replaceWith(rest)
}

const setSign = (note: ScoreNote, sign: Sign) => {
    removeAll(note.element, "accidental")
    if (sign) put(note.element, create(note.element, "accidental", sign))
}

const toggleTie = (score: Score, note: ScoreNote) => {
    const target = tieTarget(score, note)
    if (!target) return
    if (isTied(note)) {
        removeTie(note.element, "start")
        removeTie(target.element, "stop")
        return
    }
    for (const [{ element }, type] of [[note, "start"], [target, "stop"]] as const) {
        put(element, create(element, "tie", undefined, { type }))
        addNotation(element, "tied", { type })
    }
}

/** Changes the key signature that counts for this note, up to the next one. */
const setKey = (score: Score, note: ScoreNote, fifths: number) => {
    const measures = score.parts[note.part].slice(0, note.measure + 1).reverse()
    const sign = measures.map((m) => m.element.querySelector("attributes > key > fifths")).find(Boolean)
    if (sign) {
        sign.textContent = String(fifths)
        return
    }
    const first = measures[measures.length - 1].element
    const attributes = child(first, "attributes") ?? first.insertBefore(create(first, "attributes"), first.firstChild)
    const key = create(attributes, "key")
    key.append(create(key, "fifths", String(fifths)))
    attributes.insertBefore(key, Array.from(attributes.children).find((c) => c.tagName !== "divisions") ?? null)
}

const MARK = "corrected"

/** Whether the notes were corrected by hand after they were read. */
export const isCorrected = (musicXml: string) => musicXml.includes(`<miscellaneous-field name="${MARK}">`)

const markCorrected = (document: Document) => {
    const root = document.documentElement
    if (root.querySelector(`miscellaneous-field[name="${MARK}"]`)) return
    const identification = child(root, "identification") ?? root.insertBefore(create(root, "identification"), child(root, "part-list") ?? null)
    const miscellaneous = child(identification, "miscellaneous") ?? identification.appendChild(create(identification, "miscellaneous"))
    miscellaneous.append(create(miscellaneous, "miscellaneous-field", "yes", { name: MARK }))
}

const perform = (score: Score, note: ScoreNote, edit: Edit) => {
    switch (edit.type) {
        case "move":
            return note.rest ? undefined : move(score, note, edit.steps)
        case "sign":
            return note.rest ? undefined : setSign(note, edit.sign)
        case "length":
            return setLength(score, note, edit.kind, edit.dotted)
        case "rest":
            return note.rest ? toNote(score, note) : toRest(score, note)
        case "tie":
            return toggleTie(score, note)
        case "insert":
            return insertAfter(score, note)
        case "delete":
            return remove(score, note)
        case "key":
            return setKey(score, note, edit.fifths)
    }
}

/** Applies a correction and says which note is selected afterwards. */
export const applyEdit = (musicXml: string, index: number, edit: Edit): { musicXml: string; selected: number } => {
    const document = parseMusicXml(musicXml)
    const before = readScore(document)
    const note = before.notes[index]
    if (!note) return { musicXml, selected: index }
    perform(before, note, edit)

    // Signs count per measure; a tie may carry one into the next measures, a key goes further.
    const after = readScore(document)
    const last = edit.type === "key" ? after.parts[note.part].length - 1 : Math.min(note.measure + 1, after.parts[note.part].length - 1)
    for (let measure = edit.type === "key" ? 0 : note.measure; measure <= last; measure++) applySigns(after, note.part, measure)
    if (["length", "rest", "insert", "delete"].includes(edit.type)) applyBeams(after, note.part, note.measure)
    markCorrected(document)

    let selected = index
    if (edit.type === "insert") selected = chordOf(before, note).slice(-1)[0].index + 1
    if (edit.type === "rest") selected = chordOf(before, note)[0].index
    return { musicXml: new XMLSerializer().serializeToString(document), selected: Math.min(selected, after.notes.length - 1) }
}

/** Rests over several measures are drawn as one sign, so their single measures cannot be chosen. */
const inLongRest = (score: Score, note: ScoreNote) =>
    score.parts[note.part].slice(0, note.measure + 1).some(({ element }, i) => {
        const count = Number(element.querySelector("multiple-rest")?.textContent ?? 0)
        return i + count > note.measure
    })

/** The next (1) or previous (-1) note that can be chosen; without a start, the first one. */
export const stepFrom = (score: Score, index: number | undefined, direction: 1 | -1): number | undefined => {
    for (let i = index === undefined ? 0 : index + direction; i >= 0 && i < score.notes.length; i += index === undefined ? 1 : direction) {
        if (!inLongRest(score, score.notes[i])) return i
    }
    return undefined
}

export interface NoteInfo {
    measureNumber: string
    rest: boolean
    kind?: Kind
    dotted: boolean
    sign: Sign
    key: number
    tied: boolean
    canTie: boolean
    grace: boolean
    /** How much the measure is too long (positive) or too short, in parts of a whole note. */
    surplus: number
}

/** What the editor shows about the selected note. */
export const describeNote = (score: Score, index: number): NoteInfo | undefined => {
    const note = score.notes[index]
    if (!note) return undefined
    const measure = score.parts[note.part][note.measure]
    const surplus = measure.length - measure.nominal
    const sign = textOf(note.element, "accidental")
    return {
        measureNumber: measure.number,
        rest: note.rest,
        kind: kindOf(note.element),
        dotted: !!child(note.element, "dot"),
        sign: sign in SIGN_ALTERS ? (sign as Sign) : null,
        key: measure.key,
        tied: isTied(note),
        canTie: !!tieTarget(score, note),
        grace: note.grace,
        surplus: Math.abs(surplus) < 1e-6 || (measure.implicit && surplus < 0) ? 0 : surplus,
    }
}
