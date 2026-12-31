import { $api } from "@/src/api/client"
import type { NoteDetail } from "@/src/api/types"
import { pdfKey } from "./notePdf"

export type PlaylistSource =
    | { kind: "note"; noteId: string }
    | { kind: "part"; clubId: string; scoreId: string; partId: string }
    | { kind: "concert"; concertId: string }
    | { kind: "event"; clubId: string; eventId: string }

export interface PlayItem {
    key: string
    title: string
    /** Free-text hint from the program ("nur 1. Teil", "Solo: Trompete"). */
    hint?: string
    /** Library note backing this item, if any. */
    noteId?: string
    /** Key of the PDF to show (see notePdf.ts); undefined when there is nothing to show. */
    pdfKey?: string
    pdfAvailable: boolean
    /** Why the program entry resolved to this PDF (event playlists only). */
    match?: "part" | "choosePart" | "own" | "wikidata" | "title" | "none"
    /** Club archive score behind the entry, its club, the member's part and all parts to switch to. */
    clubId?: string
    scoreId?: string
    partId?: string
    partName?: string
    parts?: { id: string; name: string; ownSection: boolean }[]
}

export interface Playlist {
    title: string
    items: PlayItem[]
    isLoading: boolean
    isError: boolean
    /** GET path + raw response, stored as-is when the setlist is saved offline. */
    apiPath: string
    response: unknown
}

export const playlistApiPath = (source: PlaylistSource): string => {
    switch (source.kind) {
        case "note":
            return `/v1/elements/notes/${source.noteId}`
        case "part":
            return `/v1/clubs/${source.clubId}/scores/${source.scoreId}`
        case "concert":
            return `/v1/concerts/${source.concertId}`
        case "event":
            return `/v1/clubs/${source.clubId}/events/${source.eventId}/program/playlist`
    }
}

export const sourceKey = (source: PlaylistSource): string => {
    switch (source.kind) {
        case "note":
            return `note:${source.noteId}`
        case "part":
            return pdfKey(source)
        case "concert":
            return `concert:${source.concertId}`
        case "event":
            return `event:${source.clubId}:${source.eventId}`
    }
}

/** A single part of the club, like a playlist with one piece. */
const usePartPlaylist = (source: PlaylistSource): Playlist => {
    const isPart = source.kind === "part"
    const { clubId, scoreId, partId } = isPart ? source : { clubId: "", scoreId: "", partId: "" }
    const { data, isLoading, isError } = $api.useQuery("get", "/v1/clubs/{clubId}/scores/{scoreId}", { params: { path: { clubId, scoreId } } }, { enabled: isPart })
    const title = data?.title ?? ""
    const part = data?.parts?.find((p) => p.id === partId)
    const key = pdfKey({ kind: "part", clubId, scoreId, partId })
    return {
        title,
        items: part ? [{ key, title, pdfKey: key, pdfAvailable: true, partName: part.name }] : [],
        isLoading,
        isError,
        apiPath: playlistApiPath(source),
        response: data,
    }
}

/** The program of an event with whatever the player has for each piece. */
const useEventPlaylist = (source: PlaylistSource): Playlist => {
    const isEvent = source.kind === "event"
    const { clubId, eventId } = isEvent ? source : { clubId: "", eventId: "" }
    const params = { params: { path: { clubId, eventId } } }
    const program = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}/program/playlist", params, { enabled: isEvent })
    const detail = $api.useQuery("get", "/v1/clubs/{clubId}/events/{eventId}", params, { enabled: isEvent, retry: false })
    return {
        title: (detail.data as { summary?: string } | undefined)?.summary ?? "",
        items: (Array.isArray(program.data) ? program.data : []).map((e, i) => ({
            key: e.entryId ?? String(i),
            title: e.title ?? "",
            hint: e.noteText ?? undefined,
            noteId: e.noteId ?? undefined,
            pdfKey: e.partId && e.scoreId ? pdfKey({ kind: "part", clubId, scoreId: e.scoreId, partId: e.partId }) : (e.noteId ?? undefined),
            pdfAvailable: !!e.pdfAvailable,
            match: e.match,
            clubId,
            scoreId: e.scoreId ?? undefined,
            partId: e.partId ?? undefined,
            partName: e.partName ?? undefined,
            parts: e.parts?.map((p) => ({ id: p.id ?? "", name: p.name ?? "", ownSection: !!p.ownSection })),
        })),
        isLoading: program.isLoading,
        isError: program.isError,
        apiPath: playlistApiPath(source),
        response: program.data,
    }
}

/**
 * Turns any playable source into one ordered list of pieces. All queries
 * are declared unconditionally (rules of hooks) and only the matching one runs.
 */
export const usePlaylist = (source: PlaylistSource): Playlist => {
    const part = usePartPlaylist(source)
    const event = useEventPlaylist(source)
    const note = $api.useQuery(
        "get",
        "/v1/elements/notes/{noteId}",
        { params: { path: { noteId: source.kind === "note" ? source.noteId : "" } } },
        { enabled: source.kind === "note" },
    )
    const concert = $api.useQuery(
        "get",
        "/v1/concerts/{concertId}",
        { params: { path: { concertId: source.kind === "concert" ? source.concertId : "" } } },
        { enabled: source.kind === "concert" },
    )
    switch (source.kind) {
        case "note": {
            const current = (note.data as NoteDetail | undefined)?.currentNote
            return {
                title: current?.name ?? "",
                items: current
                    ? [{
                          key: current.id ?? source.noteId,
                          title: current.name ?? "",
                          noteId: current.id,
                          pdfKey: current.id,
                          pdfAvailable: !!current.pdfAvailable,
                      }]
                    : [],
                isLoading: note.isLoading,
                isError: note.isError,
                apiPath: playlistApiPath(source),
                response: note.data,
            }
        }
        case "part":
            return part
        case "concert": {
            const entries = [...(concert.data?.noteInConcerts ?? [])].sort(
                (a, b) => (a.placeInConcert ?? 0) - (b.placeInConcert ?? 0),
            )
            return {
                title: concert.data?.title ?? "",
                items: entries.map((e, i) => ({
                    key: `${e.noteInConcert?.id ?? "x"}-${i}`,
                    title: e.noteInConcert?.name ?? "",
                    noteId: e.noteInConcert?.id,
                    pdfKey: e.noteInConcert?.id,
                    pdfAvailable: !!e.noteInConcert?.pdfAvailable,
                })),
                isLoading: concert.isLoading,
                isError: concert.isError,
                apiPath: playlistApiPath(source),
                response: concert.data,
            }
        }
        case "event":
            return event
    }
}
