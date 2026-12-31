import { useQueries } from "@tanstack/react-query"
import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import { loadScore } from "@/src/offline/scoreStore"
import type { PlayItem } from "./usePlaylist"

export const fetchScoreRemote = async (noteId: string): Promise<string | undefined> =>
    (await axios.get<{ musicXml?: string }>(`${apiURL}/v1/elements/notes/${noteId}/score`)).data.musicXml

/** The own piece behind an item. Club parts are other sheets, so read notes do not belong to them. */
export const scoreNoteId = (item: PlayItem | undefined): string | undefined =>
    item?.noteId && (!item.pdfKey || item.pdfKey === item.noteId) ? item.noteId : undefined

/** Notes read from photos for the given pieces: undefined while loading, null if there are none. */
export const useScores = (items: (PlayItem | undefined)[]) => {
    const noteIds = [...new Set(items.map(scoreNoteId).filter((id): id is string => !!id))]
    return useQueries({
        queries: noteIds.map((noteId) => ({
            queryKey: ["note-score-xml", noteId],
            queryFn: async () => (await loadScore(noteId, fetchScoreRemote)) ?? null,
            // The copy on the device has to answer when there is no network.
            networkMode: "always" as const,
            retry: false,
        })),
        combine: (results) => Object.fromEntries(noteIds.map((id, i) => [id, results[i].isError ? null : results[i].data])),
    })
}
