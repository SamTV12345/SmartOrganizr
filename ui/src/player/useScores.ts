import { useQueries } from "@tanstack/react-query"
import { http as axios } from "@/src/api/client"
import { loadScore } from "@/src/offline/scoreStore"
import { notesUrl } from "./notePdf"
import type { PlayItem } from "./usePlaylist"

export const fetchScoreRemote = async (sheetKey: string): Promise<string | undefined> =>
    (await axios.get<{ musicXml?: string }>(notesUrl(sheetKey))).data.musicXml

/** The sheet behind an item, the own piece or a part of the club, as a key (see notePdf.ts). */
export const itemSheetKey = (item: PlayItem | undefined): string | undefined => item?.pdfKey ?? item?.noteId

/** Notes read from photos for the given items: undefined while loading, null if there are none. */
export const useScores = (items: (PlayItem | undefined)[]) => {
    const keys = [...new Set(items.map(itemSheetKey).filter((key): key is string => !!key))]
    return useQueries({
        queries: keys.map((key) => ({
            queryKey: ["note-score-xml", key],
            queryFn: async () => (await loadScore(key, fetchScoreRemote)) ?? null,
            // The copy on the device has to answer when there is no network.
            networkMode: "always" as const,
            retry: false,
        })),
        combine: (results) => Object.fromEntries(keys.map((key, i) => [key, results[i].isError ? null : results[i].data])),
    })
}
