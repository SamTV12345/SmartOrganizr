import {setNotesSearched, setNotesSearchText} from "../../store/CommonSlice";
import {useAppDispatch, useAppSelector} from "../../store/hooks";
import {Page} from "../../models/Page";
import { http as axios } from "@/src/api/client";
import {ElementEmbeddedContainer} from "../../models/ElementEmbeddedContainer";
import {NoteItem} from "../../models/NoteItem";
import {useDebounce} from "../../utils/DebounceHook";
import {apiURL} from "../../Keycloak";
import {useEffect} from "react";
import {Input} from "@/components/ui/input";
import {useTranslation} from "react-i18next";

export const ElementSearchBar = ()=>{
    const {t} = useTranslation()
    const dispatch = useAppDispatch()
    const text = useAppSelector(state=>state.commonReducer.noteSearchText)

    const loadNotes = async (link:string)=>{
        const notesInPage: Page<ElementEmbeddedContainer<NoteItem>> = await new Promise<Page<ElementEmbeddedContainer<NoteItem>>>(resolve=>{
            axios.get(link)
                .then(resp=>resolve(resp.data))
                .catch((error)=>{
                    console.log(error)
                })})
        if(notesInPage !== undefined){
          dispatch(setNotesSearched(notesInPage))
        }
    }

    useEffect(()=>{
            // The start page may already have put a search text into the store.
            loadNotes(apiURL+`/v1/elements/notes?page=0${text ? `&noteName=${encodeURIComponent(text)}` : ""}`)
        },[])

    useDebounce(()=>{
        loadNotes(apiURL+`/v1/elements/notes?page=0&noteName=${encodeURIComponent(text)}`)
        },
        1000,[text])

    return (
        <div className="w-full">
            <Input
                value={text}
                onChange={v=>dispatch(setNotesSearchText(v.target.value))}
                placeholder={t("searchPage.notePlaceholder")}
                className="w-full"
            />
        </div>
    )

}
