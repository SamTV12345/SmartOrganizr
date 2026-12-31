import type { GraphicalMeasure, OpenSheetMusicDisplay } from "opensheetmusicdisplay"
import { readScore, parseMusicXml, SEMITONES } from "./scoreNotes"

/** Where a note of the MusicXML stands on the screen. */
export interface DrawnNote {
    element: SVGElement
    /** From 1. */
    page: number
}

const key = (...parts: (string | number | boolean)[]) => parts.join("/")

/** What the library knows about a note and its drawing, beyond its declared types. */
type Drawn = {
    vfnoteIndex: number
    getSVGGElement?: () => SVGGElement | null
}

const drawnInMeasure = (measure: GraphicalMeasure, add: (key: string, note: DrawnNote) => void) => {
    const page = measure.ParentMusicSystem?.Parent?.PageNumber ?? 1
    for (const entry of measure.staffEntries.flatMap((staffEntry) => staffEntry.graphicalVoiceEntries)) {
        for (const graphical of entry.notes) {
            const { sourceNote } = graphical
            const { vfnoteIndex, getSVGGElement } = graphical as unknown as Drawn
            const group = getSVGGElement?.call(graphical)
            if (!group) continue
            const voice = sourceNote.ParentVoiceEntry
            const element = group.querySelectorAll<SVGGElement>(".vf-notehead")[vfnoteIndex] ?? group
            const pitch = sourceNote.Pitch
            // Octaves of the library are three lower than those of MusicXML.
            const height = sourceNote.isRest() || !pitch ? "rest" : `${pitch.FundamentalNote}.${pitch.Octave + 3}`
            const place = [sourceNote.SourceMeasure.measureListIndex, sourceNote.ParentStaff.idInMusicSheet, voice.ParentVoice.VoiceId]
            add(key(...place, Math.round(voice.Timestamp.RealValue * 1000), voice.IsGrace, height), { element, page })
        }
    }
}

/** Finds the drawing of each note of the MusicXML, in its order; notes that are not drawn are missing. */
export const findDrawnNotes = (display: OpenSheetMusicDisplay, musicXml: string): (DrawnNote | undefined)[] => {
    const found = new Map<string, DrawnNote[]>()
    const add = (at: string, note: DrawnNote) => found.set(at, [...(found.get(at) ?? []), note])
    for (const measure of display.GraphicSheet.MeasureList.flat()) if (measure) drawnInMeasure(measure, add)
    return readScore(parseMusicXml(musicXml)).notes.map((note) => {
        const height = note.rest ? "rest" : `${SEMITONES[note.step]}.${note.octave}`
        // Equal notes at the same moment come in the same order.
        return found.get(key(note.measure, note.part, note.voice, Math.round(note.start * 1000), note.grace, height))?.shift()
    })
}

const MAX_DISTANCE = 48

/** The note next to a point on the screen, if one is near enough for a finger. */
export const nearestNote = (notes: (DrawnNote | undefined)[], x: number, y: number): number | undefined => {
    let nearest: number | undefined
    let distance = MAX_DISTANCE
    notes.forEach((note, index) => {
        const box = note?.element.getBoundingClientRect()
        if (!box?.width) return
        const d = Math.hypot(box.x + box.width / 2 - x, box.y + box.height / 2 - y)
        if (d < distance) [nearest, distance] = [index, d]
    })
    return nearest
}

/** Marks notes with a class of its own and takes it away from the others. */
export const markNotes = (notes: (DrawnNote | undefined)[], indexes: number[], className: string) => {
    notes.forEach((note, index) => note?.element.classList.toggle(className, indexes.includes(index)))
}
