import { http as axios } from "@/src/api/client"
import { apiURL } from "@/src/Keycloak"

// Push notifications on this device. The browser holds the subscription, the server a copy
// of it; the choices are kept here per user, because they are about this device.

export interface PushChoice {
    events: boolean
    messages: boolean
}

/** "install": iPhones and iPads allow it only for apps on the home screen. */
export type PushSupport = "ok" | "install" | "unsupported"

export class PushDeniedError extends Error {}

const ALL: PushChoice = { events: true, messages: true }
const storageKey = (userId: string) => `smartorganizr.push.${userId}`

type Stored = PushChoice & { id: string }

const readStored = (userId: string): Stored | undefined => {
    try {
        return JSON.parse(window.localStorage.getItem(storageKey(userId)) ?? "null") ?? undefined
    } catch {
        return undefined
    }
}

/** What is switched on for this user on this device; undefined if nothing. */
export const pushChoice = (userId: string): PushChoice | undefined => readStored(userId)

export const pushSupport = (): PushSupport => {
    const { navigator } = window
    const isApple = /iPad|iPhone|iPod/.test(navigator.userAgent) || (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1)
    const isInstalled = window.matchMedia("(display-mode: standalone)").matches || (navigator as { standalone?: boolean }).standalone === true
    if (isApple && !isInstalled) return "install"
    return "serviceWorker" in navigator && "PushManager" in window && "Notification" in window ? "ok" : "unsupported"
}

const registration = async () => {
    const found = await navigator.serviceWorker.getRegistration("/ui/")
    if (!found) throw new Error("no service worker")
    return navigator.serviceWorker.ready
}

const toBytes = (base64: string) => {
    const text = atob(base64.replace(/-/g, "+").replace(/_/g, "/"))
    return Uint8Array.from(text, (letter) => letter.charCodeAt(0))
}

const isSameKey = (subscription: PushSubscription, key: Uint8Array) => {
    const used = subscription.options?.applicationServerKey
    if (!used) return true // not told by every browser
    const bytes = new Uint8Array(used)
    return bytes.length === key.length && bytes.every((byte, i) => byte === key[i])
}

/** The subscription of the browser, a new one if there is none for the key of this server. */
const subscribe = async (): Promise<PushSubscription> => {
    const { pushManager } = await registration()
    const key = toBytes((await axios.get<{ publicKey: string }>(`${apiURL}/v1/push/key`)).data.publicKey)
    const existing = await pushManager.getSubscription()
    if (existing && isSameKey(existing, key)) return existing
    await existing?.unsubscribe()
    return pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key })
}

const store = async (userId: string, choice: PushChoice, language: string) => {
    const { endpoint, keys } = (await subscribe()).toJSON()
    const body = { endpoint, p256dh: keys?.p256dh, auth: keys?.auth, language: language.startsWith("de") ? "de" : "en", ...choice }
    const { id } = (await axios.put<{ id: string }>(`${apiURL}/v1/push/subscriptions`, body)).data
    window.localStorage.setItem(storageKey(userId), JSON.stringify({ ...choice, id }))
}

/** Must be called from a tap: the browser asks for permission. */
export const enablePush = async (userId: string, language: string): Promise<PushChoice> => {
    if ((await Notification.requestPermission()) !== "granted") throw new PushDeniedError()
    await store(userId, ALL, language)
    return ALL
}

export const changePush = (userId: string, choice: PushChoice, language: string) => store(userId, choice, language)

/** Ends it on the device first, so nothing arrives even if the server cannot be reached. */
export const disablePush = async (userId: string): Promise<void> => {
    const stored = readStored(userId)
    window.localStorage.removeItem(storageKey(userId))
    const found = await navigator.serviceWorker?.getRegistration("/ui/")
    await (await found?.pushManager?.getSubscription())?.unsubscribe()
    if (stored) await axios.delete(`${apiURL}/v1/push/subscriptions/${stored.id}`)
}

/**
 * At the start of the app: browsers replace subscriptions now and then, and somebody else
 * may have signed in, who must not see what is meant for the one before.
 */
export const restorePush = async (userId: string, language: string): Promise<void> => {
    if (pushSupport() !== "ok") return
    const stored = readStored(userId)
    if (stored && Notification.permission === "granted") {
        await store(userId, { events: stored.events, messages: stored.messages }, language)
    } else {
        // Switched off in the settings of the browser, or never on for this user.
        await disablePush(userId)
    }
}
