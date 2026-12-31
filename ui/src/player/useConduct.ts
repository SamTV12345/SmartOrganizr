import { useCallback, useEffect, useRef, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { $api, authFetch, http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"
import type { PlayItem, PlaylistSource } from "./usePlaylist"

export const CONDUCT_KEY = ["get", "/v1/clubs/{clubId}/events/{eventId}/conduct"]
/** The server forgets a conductor after 15 minutes without a sign of life. */
const SIGN_OF_LIFE_MS = 5 * 60_000
const RETRY_MS = 3000
const LEAVE_MS = 1000

/** Survives a reload of the page, but not closing the tab. */
const remembered = (key: string) => {
    try {
        return window.sessionStorage.getItem(key) === "1"
    } catch {
        return false
    }
}
const remember = (key: string, conducting: boolean) => {
    try {
        if (conducting) window.sessionStorage.setItem(key, "1")
        else window.sessionStorage.removeItem(key)
    } catch {
        /* private mode: conducting ends with a reload */
    }
}

const isRefused = (error: unknown) => {
    const status = (error as { response?: { status?: number } }).response?.status
    return status !== undefined && status >= 400 && status < 500
}

/**
 * Leading through the program of an event: whatever piece the conductor opens, the others
 * open as well. `openEntry` answers false while it does not know the piece yet.
 */
export const useConduct = (source: PlaylistSource, piece: PlayItem | undefined, openEntry: (entryId: string) => boolean) => {
    const queryClient = useQueryClient()
    const entryId = piece?.key
    const isEvent = source.kind === "event"
    const { clubId, eventId } = isEvent ? source : { clubId: "", eventId: "" }
    const url = `${apiURL}/v1/clubs/${clubId}/events/${eventId}/conduct`
    const storageKey = `smartorganizr.conduct.${eventId}`

    const { data, dataUpdatedAt } = $api.useQuery(
        "get",
        "/v1/clubs/{clubId}/events/{eventId}/conduct",
        { params: { path: { clubId, eventId } } },
        { enabled: isEvent, retry: false },
    )
    const [conducting, setConducting] = useState(() => isEvent && remembered(storageKey))
    const [following, setFollowing] = useState(true)
    /** Since when the server knows that this device conducts. */
    const [knownSince, setKnownSince] = useState(Infinity)

    const stop = useCallback(() => {
        remember(storageKey, false)
        setConducting(false)
        setKnownSince(Infinity)
    }, [storageKey])

    // Tell where we are, again after a failure and as a sign of life; one request after the other.
    const latest = useRef<string | undefined>(undefined)
    const queue = useRef<Promise<void>>(Promise.resolve())
    useEffect(() => {
        latest.current = conducting ? entryId : undefined
        if (!conducting || !entryId) return
        let timer = 0
        const tell = async () => {
            if (latest.current !== entryId) return
            let wait = SIGN_OF_LIFE_MS
            try {
                await axios.put(url, { entryId })
                if (latest.current === entryId) setKnownSince((since) => Math.min(since, Date.now()))
                void queryClient.invalidateQueries({ queryKey: CONDUCT_KEY })
            } catch (error) {
                if (isRefused(error)) return stop()
                wait = RETRY_MS
            }
            if (latest.current === entryId) timer = window.setTimeout(enqueue, wait)
        }
        const enqueue = () => {
            queue.current = queue.current.then(tell)
        }
        enqueue()
        return () => window.clearTimeout(timer)
    }, [conducting, entryId, url, queryClient, stop])

    const end = useCallback(() => {
        latest.current = undefined
        queue.current = queue.current
            .then(() => authFetch(url, { method: "DELETE", keepalive: true }))
            .then(() => queryClient.invalidateQueries({ queryKey: CONDUCT_KEY }))
            // Without network it ends by itself.
            .catch(() => undefined)
        return queue.current
    }, [url, queryClient])

    // Closing the player ends it. A moment later, because React may mount it again at once.
    const isConducting = useRef(conducting)
    isConducting.current = conducting
    const closing = useRef(0)
    useEffect(() => {
        window.clearTimeout(closing.current)
        return () => {
            if (!isConducting.current) return
            closing.current = window.setTimeout(() => {
                remember(storageKey, false)
                void end()
            })
        }
    }, [end, storageKey])

    // Somebody else took over.
    useEffect(() => {
        if (conducting && dataUpdatedAt > knownSince && data?.active && !data.mine) stop()
    }, [conducting, data, dataUpdatedAt, knownSince, stop])

    // Follow each piece once, so that everybody can still look something up in between.
    const followed = useRef<string | undefined>(undefined)
    const target = !conducting && following && data?.active ? data.entryId : undefined
    useEffect(() => {
        if (target === followed.current) return
        if (!target || openEntry(target)) followed.current = target
    }, [target, openEntry])

    const leave = async () => {
        if (!conducting) return
        stop()
        // Without network nobody should wait at the stand.
        await Promise.race([end(), new Promise((resolve) => window.setTimeout(resolve, LEAVE_MS))])
    }
    const toggleConducting = () => {
        if (conducting) {
            void leave()
            return
        }
        remember(storageKey, true)
        setKnownSince(Infinity)
        setConducting(true)
    }

    return {
        mayConduct: !!data?.mayConduct,
        conducting,
        toggleConducting,
        /** Before the player closes; closing may leave the whole page. */
        leave,
        /** Who leads the others, unless it is this device. */
        conductor: !conducting && data?.active ? (data.name ?? "") : undefined,
        following,
        toggleFollowing: () => setFollowing((f) => !f),
    }
}
