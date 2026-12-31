import {useRef} from "react";
import {useTranslation} from "react-i18next";
import {ElementSearchBar} from "../components/searchBars/ElementSearchBar";
import {useAppDispatch, useAppSelector} from "../store/hooks";
import {Page} from "../models/Page";
import {ElementEmbeddedContainer} from "../models/ElementEmbeddedContainer";
import {NoteItem} from "../models/NoteItem";
import { http as axios } from "@/src/api/client";
import {setNotesSearched} from "../store/CommonSlice";
import {apiURL} from "../Keycloak";
import {Waypoint} from "react-waypoint";
import {Card, CardContent, CardDescription, CardHeader, CardTitle} from "@/components/ui/card";
import {Table, TableBody, TableCell, TableHead, TableHeader, TableRow} from "@/components/ui/table";
import {Music2} from "lucide-react";
import {Link, useNavigate} from "react-router-dom";

export const SearchElementView = ()=>{
    const {t} = useTranslation()
    const searchedElements = useAppSelector(state=>state.commonReducer.elementsSearched)
    const searchText = useAppSelector(state=>state.commonReducer.noteSearchText)
    const dispatch = useAppDispatch()
    const navigate = useNavigate()

    // Guards against the refetch storm: without it, the end-of-list waypoint
    // could fire loadNotes many times before the first response lands, each
    // appending a page and re-triggering the waypoint.
    const loadingRef = useRef(false)

    const loadNotes = async (link:string)=>{
        if(searchedElements==null){
            return
        }
        if(loadingRef.current){
            return
        }
        loadingRef.current = true
        try {
            const notesInPage: Page<ElementEmbeddedContainer<NoteItem>> = (await axios.get(link)).data
            if(notesInPage !== undefined){
                dispatch(setNotesSearched({
                    _embedded: {
                        noteRepresentationModelList:[...searchedElements._embedded.noteRepresentationModelList,...notesInPage._embedded.noteRepresentationModelList]
                    },
                    page: notesInPage.page,
                } as Page<ElementEmbeddedContainer<NoteItem>>))
            }
        } catch (error) {
            console.log(error)
        } finally {
            loadingRef.current = false
        }
    }

    const hasNextPage = (p?: Page<ElementEmbeddedContainer<NoteItem>>) => {
        if (!p) return false
        return (p.page.number + 1) * p.page.size < p.page.totalElements
    }

    const buildNextPageUrl = (p: Page<ElementEmbeddedContainer<NoteItem>>) => {
        const params = new URLSearchParams()
        params.set('page', (p.page.number + 1).toString())
        if (searchText) {
            params.set('noteName', searchText)
        }
        return `${apiURL}/v1/elements/notes?${params.toString()}`
    }

    const people = (note: NoteItem) =>
        [note.author?.name, note.arranger?.name && t("scores.arrangedBy", { name: note.arranger.name })].filter(Boolean).join(", ")
    const notes = searchedElements?._embedded?.noteRepresentationModelList ?? []

    return (
        <div className="space-y-6">
            <Card>
                <CardHeader className="space-y-3">
                    <CardTitle className="flex items-center gap-2">
                        <Music2 className="size-5 text-primary"/>
                        {t("searchPage.noteSearch")}
                    </CardTitle>
                    <CardDescription>{t("searchPage.filterHint")}</CardDescription>
                    <ElementSearchBar/>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>{t("title")}</TableHead>
                                <TableHead className="hidden md:table-cell">{t("author")}</TableHead>
                                <TableHead className="hidden md:table-cell">{t("description")}</TableHead>
                                <TableHead className="hidden sm:table-cell">{t("superFolder")}</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {notes.length === 0 && (
                                <TableRow>
                                    <TableCell colSpan={4} className="text-muted-foreground h-24 text-center">
                                        {t("searchPage.noResults")}
                                    </TableCell>
                                </TableRow>
                            )}
                            {notes.map((element)=>
                                <TableRow key={element.id} className="cursor-pointer" onClick={() => navigate(`/noteManagement/notes/${element.id}`)}>
                                    <TableCell className="whitespace-normal">
                                        <Link
                                            to={`/noteManagement/notes/${element.id}`}
                                            className="font-medium hover:underline"
                                            onClick={(event) => event.stopPropagation()}
                                        >
                                            {element.name}
                                        </Link>
                                        {/* The other columns do not fit on a phone. */}
                                        <span className="text-muted-foreground block md:hidden">{people(element)}</span>
                                    </TableCell>
                                    <TableCell className="hidden whitespace-normal md:table-cell">{people(element)}</TableCell>
                                    <TableCell className="hidden whitespace-normal md:table-cell">{element.description}</TableCell>
                                    <TableCell className="hidden whitespace-normal sm:table-cell">{element.parent?.name}</TableCell>
                                </TableRow>
                            )}
                        </TableBody>
                    </Table>
                    {notes.length > 0 && hasNextPage(searchedElements) && (
                        <Waypoint onEnter={()=>{
                            if(searchedElements){
                                loadNotes(buildNextPageUrl(searchedElements))
                            }
                        }}/>
                    )}
                </CardContent>
            </Card>
        </div>
    )
}
