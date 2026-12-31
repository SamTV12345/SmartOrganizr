import {lazy} from "react";

export const ScalesHelpViewLazyLoad = lazy(()=>import('../pages/ScalesHelpView').then(module=> {
    return{default:module["ScalesHelpView"]}
}))

export const AuthorLazyLoad = lazy(()=>import('../pages/AuthorView').then(module=> {
    return{default:module["AuthorView"]}
}))

export const FolderViewLazyLoad = lazy(()=>import('../pages/FolderView').then(module=> {
    return{default:module["FolderView"]}
}))

export const SearchElementViewLazyLoad = lazy(()=>import('../pages/SearchElementView').then(module=> {
    return{default:module["SearchElementView"]}
}))

export const NoteElementDetailView = lazy(()=>import('../pages/NoteDetailView').then(module=> {
    return{default:module["NoteDetailView"]}
}))

export const ConcertViewLazyLoad = lazy(()=>import('../pages/ConcertView').then(module=> {
    return{default:module["ConcertView"]}
}))

export const ImportExportViewLazyLoad = lazy(()=>import('../pages/ImportExportView').then(module=> {
    return{default:module["ImportExportView"]}
}))

export const HelpViewLazyLoad = lazy(()=>import('../pages/HelpView').then(module=> {
    return{default:module["HelpView"]}
}))

export const InstrumentHelpViewLazyLoad = lazy(()=>import('../pages/InstrumentHelpView').then(module=> {
    return{default:module["InstrumentHelpView"]}
}))

export const InstrumentQuizViewLazyLoad = lazy(()=>import('../pages/InstrumentQuizView').then(module=> {
    return{default:module["InstrumentQuizView"]}
}))

export const PartNotesViewLazyLoad = lazy(()=>import('../pages/PartNotesView').then(module=> {
    return{default:module["PartNotesView"]}
}))
