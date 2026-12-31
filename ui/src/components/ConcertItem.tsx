import {FC, DragEvent, useEffect, useState} from "react";
import {useTranslation} from "react-i18next";
import {useQueryClient} from "@tanstack/react-query";
import {$api} from "@/src/api/client";
import {Button} from "@/components/ui/button";
import {ConcertDto} from "../models/ConcertDto";
import {Accordeon} from "./layout/Accordeon";
import {AccordeonItem} from "./layout/AccordeonItem";
import {FormInput} from "./form/FormInput";
import {FormTextArea} from "./form/FormTextArea";
import {TrashIcon} from "./icons/TrashIcon";
import {NotePicker, type PickedNote} from "./NotePicker";
import {useDateFormat} from "@/src/hooks/useDateFormat";
import {Play} from "lucide-react";
import {useNavigate} from "react-router-dom";

interface ConcertItemProps {
    concert: ConcertDto,
    keyNum: string
}

export const ConcertItem: FC<ConcertItemProps> = ({concert, keyNum}) => {
    const {t} = useTranslation()
    const navigate = useNavigate()
    const {formatDateLong} = useDateFormat()
    const queryClient = useQueryClient()

    const [title, setTitle] = useState(concert.title)
    const [description, setDescription] = useState(concert.description)
    const [location, setLocation] = useState(concert.location)
    const [hints, setHints] = useState(concert.hints)
    const [dueDate, setDueDate] = useState(new Date(concert.dueDate).toISOString().split('T')[0])
    const [notes, setNotes] = useState<PickedNote[]>([])
    const [draggedId, setDraggedId] = useState<string | null>(null)

    // The list endpoint stays lean, so the note program comes from the detail endpoint.
    const {data: detail} = $api.useQuery("get", "/v1/concerts/{concertId}", {
        params: {path: {concertId: concert.id}},
    })
    useEffect(() => {
        if (detail) {
            setNotes((detail.noteInConcerts ?? []).map(n => ({id: n.noteInConcert.id, name: n.noteInConcert.name, composer: n.noteInConcert.author?.name})))
        }
    }, [detail])

    const invalidateConcerts = () => {
        queryClient.invalidateQueries({queryKey: ["get", "/v1/concerts"]})
        queryClient.invalidateQueries({queryKey: ["get", "/v1/concerts/{concertId}"]})
    }

    const update = $api.useMutation("put", "/v1/concerts/{concertId}", {onSuccess: invalidateConcerts})
    const remove = $api.useMutation("delete", "/v1/concerts/{concertId}", {onSuccess: invalidateConcerts})

    // The update endpoint has replace semantics: it always carries all fields
    // plus the complete ordered note id list.
    const saveConcert = (noteIds: string[]) => {
        update.mutate({
            params: {path: {concertId: concert.id}},
            body: {
                title,
                description,
                location,
                hints,
                dueDate: new Date(dueDate).toISOString(),
                noteIds,
            },
        })
    }

    const noteIds = notes.map(n => n.id)

    const onNoteDrop = (e: DragEvent<HTMLDivElement>, target: PickedNote) => {
        e.preventDefault()
        if (!draggedId || draggedId === target.id) {
            return
        }
        const reordered = notes.filter(n => n.id !== draggedId)
        const dragged = notes.find(n => n.id === draggedId)!
        reordered.splice(reordered.findIndex(n => n.id === target.id), 0, dragged)
        setNotes(reordered)
        setDraggedId(null)
    }

    return <Accordeon keyNum={keyNum}>
        <div className="flex flex-wrap items-end gap-2 pb-2">
            <div className="min-w-48 grow">
                <FormInput className="text-xl" id="title" label={t('concert')} value={title}
                           onChange={setTitle}
                           onBlur={() => saveConcert(noteIds)}/>
            </div>
            {notes.length > 0 && <Button variant="outline" size="sm" onClick={() => navigate(`/play/concert/${concert.id}`)}>
                <Play className="size-4"/>
                {t('player.playConcert')}
            </Button>}
            <TrashIcon label={t('deleteConcert')} onClick={() => remove.mutate({params: {path: {concertId: concert.id}}})}/>
        </div>
        <p className="text-muted-foreground pb-2">
            {[formatDateLong(concert.dueDate), concert.location].filter(Boolean).join(", ")}
        </p>
        <AccordeonItem title={t('containedNotes')} first>
            <NotePicker label={t("addNoteToConcert")} existingIds={noteIds} onPick={(note) => {
                const nextNotes = [...notes, note]
                setNotes(nextNotes)
                saveConcert(nextNotes.map(n => n.id))
            }}/>
            <div className="mt-4 grid grid-cols-1 gap-1">
                {notes.length === 0 && <div className="text-sm text-muted-foreground">{t('noNotesInConcert')}</div>}
                {notes.map(note => <div key={note.id} className="flex items-center gap-2" draggable
                                        onDragStart={(e) => {
                                            setDraggedId(note.id)
                                            e.dataTransfer.effectAllowed = "move"
                                        }}
                                        onDragOver={(e) => {
                                            e.preventDefault()
                                            e.dataTransfer.dropEffect = "move"
                                        }}
                                        onDrop={(e) => onNoteDrop(e, note)}>
                    <span className="min-w-0 flex-1">
                        <span className="block">{note.name}</span>
                        {note.composer && <span className="text-muted-foreground block text-sm">{note.composer}</span>}
                    </span>
                    <TrashIcon label={t("program.remove")} onClick={() => {
                        const nextNotes = notes.filter(n => n.id !== note.id)
                        setNotes(nextNotes)
                        saveConcert(nextNotes.map(n => n.id))
                    }}/>
                </div>)}
            </div>
            <div className="flex flex-row-reverse mt-4">
                <Button disabled={update.isPending} onClick={() => saveConcert(noteIds)}>{t('save')}</Button>
            </div>
        </AccordeonItem>

        <AccordeonItem title={t('concertDetails')}>
            <div className="grid gap-4 sm:grid-cols-2">
                <FormInput id="date" type="date" label={t('appearanceDate')} value={dueDate} onChange={setDueDate}/>
                <FormInput id="location" label={t('location')} value={location} onChange={setLocation}/>
                <FormInput id="description" label={t('description')} value={description} onChange={setDescription}/>
                <div className="flex flex-row-reverse sm:col-span-2">
                    <Button disabled={update.isPending} onClick={() => saveConcert(noteIds)}>{t('save')}</Button>
                </div>
            </div>
        </AccordeonItem>

        <AccordeonItem title={t('hints')}>
            <FormTextArea value={hints} onChange={setHints}/>
            <div className="flex flex-row-reverse mt-4">
                <Button disabled={update.isPending} onClick={() => saveConcert(noteIds)}>{t('save')}</Button>
            </div>
        </AccordeonItem>
    </Accordeon>
}
