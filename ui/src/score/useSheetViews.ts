import { useQueries, useQueryClient } from "@tanstack/react-query"
import { useCallback, useEffect } from "react"
import { loadView, saveView, sendViews, type SheetView } from "./sheetViews"

const queryKey = (sheetKey: string) => ["sheet-view", sheetKey]

/** What was chosen for the given sheets: undefined while loading, null if nothing was. */
export const useSheetViews = (sheetKeys: (string | undefined)[]) => {
    const queryClient = useQueryClient()
    const keys = [...new Set(sheetKeys.filter((key): key is string => !!key))]
    const views: Record<string, SheetView | null | undefined> = useQueries({
        queries: keys.map((key) => ({
            queryKey: queryKey(key),
            queryFn: async () => (await loadView(key)) ?? null,
            // The copy on the device has to answer when there is no network.
            networkMode: "always" as const,
            retry: false,
        })),
        combine: (results) => Object.fromEntries(keys.map((key, i) => [key, results[i].isError ? null : results[i].data])),
    })

    const change = useCallback(
        (sheetKey: string, view: SheetView) => {
            // An answer that is on its way is older than this.
            void queryClient.cancelQueries({ queryKey: queryKey(sheetKey) })
            queryClient.setQueryData(queryKey(sheetKey), view)
            saveView(sheetKey, view).catch(console.error)
        },
        [queryClient],
    )

    useEffect(() => {
        const send = () => void sendViews()
        send()
        window.addEventListener("online", send)
        return () => window.removeEventListener("online", send)
    }, [])

    return { views, change }
}
