import { useEffect, useState } from "react"
import { type Collection, type CollectionPage, openCollection, TooManyPagesError } from "./collection"

export type CollectionState =
    | { status: "opening" }
    | { status: "reading"; done: number; total: number }
    | { status: "ready"; collection: Collection; pages: CollectionPage[] }
    | { status: "tooMany" }
    | { status: "failed" }

/** Opens a PDF and reads the headings of all its pages. */
export const useCollection = (file: File): CollectionState => {
    const [state, setState] = useState<CollectionState>({ status: "opening" })
    useEffect(() => {
        let cancelled = false
        let collection: Collection | undefined
        const read = async () => {
            const opened = await openCollection(file)
            collection = opened
            const pages: CollectionPage[] = []
            for (let index = 0; index < opened.pageCount; index++) {
                if (cancelled) break
                setState({ status: "reading", done: index, total: opened.pageCount })
                pages.push(await opened.readPage(index))
            }
            if (cancelled) opened.close()
            else setState({ status: "ready", collection: opened, pages })
        }
        read().catch((error) => {
            collection?.close()
            if (cancelled) return
            console.error(error)
            setState({ status: error instanceof TooManyPagesError ? "tooMany" : "failed" })
        })
        return () => {
            cancelled = true
            collection?.close()
        }
    }, [file])
    return state
}
