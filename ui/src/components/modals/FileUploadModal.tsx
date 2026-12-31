import {createPortal} from "react-dom";
import {refreshOfflinePdfIfSaved} from "@/src/offline/offlineSheetMusic";
import {downloadNotePdfBlob} from "@/src/player/notePdf";
import {useAppDispatch, useAppSelector} from "../../store/hooks";
import {ChangeEvent, FC, useRef, useState} from "react";
import {setNotePDFUploadOpen} from "../../ModalSlice";
import {Trans, useTranslation} from "react-i18next";
import {useQueryClient} from "@tanstack/react-query";
import { http as axios, parentDecksQueryKey } from "@/src/api/client";
import {apiURL} from "../../Keycloak";

type FileUploadModalProps = {

}

type MyFile = {
    name: string,
    content: string
}
type DragState = "none" | "allowed" | "invalid"

export const FileUploadModal:FC<FileUploadModalProps> = () => {
    const dispatch = useAppDispatch()
    const {t} = useTranslation()
    const queryClient = useQueryClient()
    const openModal = useAppSelector(state => state.modalReducer.openNotePDFUpload)
    const selectedNote = useAppSelector(state=>state.modalReducer.selectedFolder)
    const [files, setFiles] = useState<MyFile[]>([])
    const [dragState, setDragState] = useState<DragState>("none")
    const [uploading, setUploading] = useState(false)
    const [uploadError, setUploadError] = useState(false)
    const fileInputRef = useRef<HTMLInputElement>(null)

    const readFile = (file: File) => {
        return new Promise<MyFile>((resolve, reject) => {
            const reader = new FileReader()
            reader.onload = () => resolve({
                name: file.name,
                content: reader.result as string
            });
            reader.onerror = reject;
            reader.readAsDataURL(file);
        })
    }

    const addFiles = async (fileList: FileList) => {
        try {
            setFiles(await Promise.all(Array.from(fileList).map(readFile)))
            setUploadError(false)
        } catch {
            setUploadError(true)
        }
    }

    const handleInputChanged = (e: ChangeEvent<HTMLInputElement>) => {
        if (e.target.files) {
            addFiles(e.target.files)
        }
    }

    const handleDragOver = (e: React.DragEvent) => {
        e.preventDefault()
        e.dataTransfer.dropEffect = "copy"
    }

    const handleDrop = (e: React.DragEvent) => {
        e.preventDefault()
        addFiles(e.dataTransfer.files)
        setDragState("none")
    }

    const close = () => {
        setFiles([])
        setUploadError(false)
        dispatch(setNotePDFUploadOpen(false))
    }

    const sendFiles = async () => {
        if (selectedNote === undefined || files.length === 0 || uploading) {
            return
        }
        setUploading(true)
        setUploadError(false)
        try {
            for (const f of files) {
                await axios.post(apiURL + `/v1/elements/${selectedNote.id}/pdf`, f.content)
            }
            // Keep a copy saved for the play mode in sync with the new upload.
            await refreshOfflinePdfIfSaved(selectedNote.id, downloadNotePdfBlob).catch(() => undefined)
            // Refresh the tree (pdfAvailable icon) and any open note detail view.
            await queryClient.invalidateQueries({queryKey: parentDecksQueryKey})
            await queryClient.invalidateQueries({queryKey: ["get", "/v1/elements/notes/{noteId}"]})
            close()
        } catch {
            setUploadError(true)
        } finally {
            setUploading(false)
        }
    }

    return openModal ? createPortal (

            <div onClick={close} tabIndex={-1} role="dialog" aria-modal="true" aria-label={t("upload-pdf")} className="fixed inset-0 z-50 bg-black/60 overflow-y-auto overflow-x-hidden p-2 sm:p-4">
                <div className="flex min-h-full items-center justify-center">
                    <div className="relative flex w-full max-h-[calc(100dvh-1rem)] flex-col justify-center rounded-2xl bg-popover shadow sm:max-h-[calc(100dvh-2rem)] md:w-2/4" onClick={e=>e.stopPropagation()}>
                        <div className="flex justify-between items-start p-4 rounded-t border-b border-border">
                            <h3 className="text-xl font-semibold">
                                <Trans>upload-pdf</Trans>
                            </h3>
                            <button type="button" className="text-muted-foreground bg-transparent hover:bg-accent hover:text-foreground rounded-lg text-sm p-1.5 ml-auto inline-flex items-center hover:bg-muted hover:text-foreground" data-modal-toggle="defaultModal" onClick={close}>
                                <svg aria-hidden="true" className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20" xmlns="http://www.w3.org/2000/svg"><path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd"></path></svg>
                                <span className="sr-only">{t('closeModal')}</span>
                            </button>
                        </div>
                        <div className="overflow-y-auto p-6 space-y-6 text-base leading-relaxed text-muted-foreground">
                            <div className="flex items-center justify-center w-full md:w-50"
                                 onDragEnter={() => setDragState("allowed")}
                                 onDragLeave={() => setDragState("none")}
                                 onDragOver={handleDragOver} onDrop={handleDrop}>
                                <label htmlFor="dropzone-file"
                                       className="flex flex-col items-center justify-center w-full h-64 border-2 border-input border-dashed rounded-lg cursor-pointer bg-card dark:hover:bg-bray-800 dark:bg-popover hover:bg-muted dark:border-border dark:hover:bg-muted">
                                    <div className="flex flex-col items-center justify-center pt-5 pb-6">
                                        <svg aria-hidden="true" className="w-10 h-10 mb-3 text-muted-foreground" fill="none" stroke="currentColor"
                                             viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
                                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2"
                                                  d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12"></path>
                                        </svg>
                                        <p className="mb-2 text-sm text-muted-foreground dark:text-muted-foreground">
                                            <Trans>click-or-upload</Trans>
                                        </p>
                                        {files.map((f, i) => {

                                            return <span key={i} className="mb-2 text-sm">{f.name}</span>
                                        })}
                                    </div>
                                    <input id="dropzone-file" ref={fileInputRef} type="file" className="hidden" onChange={handleInputChanged} accept=".pdf"/>
                                </label>
                            </div>
                            {uploadError && <p className="text-sm text-destructive">{t('pdf-upload-failed')}</p>}
                        </div>
                        <div className="flex shrink-0 items-center p-6 space-x-2 rounded-b border-t border-border">
                            <button data-modal-toggle="defaultModal" type="button" className="text-muted-foreground focus:ring-4 focus:outline-none focus:ring-ring/50 rounded-lg border border-border text-sm font-medium px-5 py-2.5 hover:text-foreground focus:z-10 bg-popover text-muted-foreground border-border hover:text-foreground focus:ring-gray-600"
                                    onClick={close}>{t('cancel')}</button>
                            <button data-modal-toggle="defaultModal" type="button" disabled={uploading || files.length === 0} className="bg-primary text-primary-foreground hover:bg-primary/90 focus:ring-4 focus:outline-none focus:ring-ring/50 font-medium rounded-lg text-sm px-5 py-2.5 text-center bg-primary hover:bg-primary focus:ring-ring/50 disabled:opacity-50 disabled:cursor-not-allowed"
                                    onClick={sendFiles}>{uploading ? t('loading') : t('send')}</button>
                        </div>
                    </div>
                </div>
            </div>, document.getElementById('modal') as HTMLElement):<div></div>
}
