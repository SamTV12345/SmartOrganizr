import { useEffect, useRef, useState } from "react"
import type { UseFormReturn } from "react-hook-form"
import type { FormValues } from "@/src/components/CreateFolderOrNote"
import { setElementSelectedAuthorName } from "@/src/ElementCreateSlice"
import { useAppDispatch } from "@/src/store/hooks"
import { readTextLines } from "@/src/utils/readText"
import { countPages, firstPageOf } from "@/src/utils/sheetPages"
import { readTitlePage, type TitlePage } from "@/src/utils/titlePage"

type NoteValues = Extract<FormValues, { type: "note" }>
type Field = "name" | "description" | "authorName" | "arrangerName"

/** Fills in the form for a new piece from the first of its pages, and counts them. */
export const useFirstPage = (form: UseFormReturn<FormValues>, files: File[]) => {
    const dispatch = useAppDispatch()
    const [reading, setReading] = useState(false)
    const [problem, setProblem] = useState<string>()
    /** What was filled in for the piece before; it does not count as typed. */
    const old = useRef<Partial<NoteValues>>({})

    const fill = (page: TitlePage) => {
        const current = form.getValues() as NoteValues
        const set = (name: Field, value: string) => {
            const isOld = current[name] === old.current[name]
            // What was typed stays. What is left from the last piece goes, also without anything new.
            if (current[name] && !isOld) return
            if (!value && !current[name]) return
            form.setValue(name, value, { shouldDirty: true, shouldValidate: name === "authorName" && !!value })
            if (name === "authorName") {
                form.setValue("authorId", "", { shouldDirty: true })
                dispatch(setElementSelectedAuthorName(value))
            }
            if (name === "arrangerName") form.setValue("arrangerId", "", { shouldDirty: true })
        }
        set("name", page.title)
        set("description", page.notes.join("\n"))
        if (page.composer) set("authorName", page.composer)
        set("arrangerName", page.arranger)
    }

    const [first] = files
    useEffect(() => {
        setProblem(undefined)
        if (!first) return
        let left = false
        const read = async () => {
            setReading(true)
            try {
                const page = readTitlePage(await readTextLines(await firstPageOf(first)))
                if (left) return
                if (page.title || page.composer) fill(page)
                if (!page.title) setProblem("sheetPages.notRead")
            } catch (error) {
                console.error(error)
                if (!left) setProblem("sheetPages.readFailed")
            } finally {
                if (!left) setReading(false)
            }
        }
        void read()
        return () => {
            left = true
            setReading(false)
        }
        // Only another first page is read again.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [first])

    useEffect(() => {
        if (files.length === 0) return
        let left = false
        // A PDF that cannot be opened is reported when it is saved.
        Promise.all(files.map((file) => countPages(file).catch(() => 1))).then(
            (counts) => !left && form.setValue("numberOfPages", counts.reduce((sum, count) => sum + count, 0), { shouldDirty: true }),
        )
        return () => {
            left = true
        }
    }, [files, form])

    return {
        reading,
        problem,
        /** The next piece starts with these values, but its first page may replace them. */
        keepAsOld: () => {
            old.current = { ...(form.getValues() as NoteValues) }
        },
        forget: () => {
            old.current = {}
        },
    }
}
