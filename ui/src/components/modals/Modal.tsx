import {useAppDispatch, useAppSelector} from "../../store/hooks";
import {setModalOpen} from "../../ModalSlice";
import {FC} from "react";
import {useTranslation} from "react-i18next";
import {createPortal} from "react-dom";

export interface ModalProps {
    children: any,
    headerText: string,
    onCancel: () => void,
    onAccept: () => void,
    onDelete: ()=>void
    cancelText:string,
    acceptText:string
}



export const Modal:FC<ModalProps>  = ({headerText,children, onCancel, onAccept, cancelText,acceptText, onDelete})=>{
    const openModal  = useAppSelector(state=>state.modalReducer.openModal)
    const dispatch = useAppDispatch()
    const {t} = useTranslation()

    return  openModal ? createPortal(<div tabIndex={-1} role="dialog" aria-modal="true" aria-label={headerText} onClick={()=>dispatch(setModalOpen(false))}
                             className="fixed inset-0 z-50 bg-black/60 overflow-y-auto overflow-x-hidden p-2 sm:p-4">
        <div className="flex min-h-full items-center justify-center">
            <div className="relative flex w-full max-h-[calc(100dvh-1rem)] flex-col justify-center rounded-2xl bg-popover shadow sm:max-h-[calc(100dvh-2rem)] md:w-2/4" onClick={(e)=>e.stopPropagation()}>
                <div className="flex justify-between items-start p-4 rounded-t border-b border-border">
                    <h3 className="text-xl font-semibold">
                        {headerText}
                    </h3>
                    <button type="button" className="text-muted-foreground bg-transparent hover:bg-accent hover:text-foreground rounded-lg text-sm p-1.5 ml-auto inline-flex items-center hover:bg-muted hover:text-foreground" data-modal-toggle="defaultModal" onClick={()=>dispatch(setModalOpen(false))}>
                        <svg aria-hidden="true" className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20" xmlns="http://www.w3.org/2000/svg"><path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd"></path></svg>
                        <span className="sr-only">{t('closeModal')}</span>
                    </button>
                </div>
                <div className="overflow-y-auto p-6 space-y-6 text-base leading-relaxed text-muted-foreground">
                        {children}
                </div>
                <div className="flex shrink-0 items-center p-6 space-x-2 rounded-b border-t border-border">
                    <button data-modal-toggle="defaultModal" type="button" className="text-muted-foreground focus:ring-4 focus:outline-none focus:ring-ring/50 rounded-lg border border-border text-sm font-medium px-5 py-2.5 hover:text-foreground focus:z-10 bg-popover text-muted-foreground border-border hover:text-foreground focus:ring-gray-600" onClick={onCancel}>{cancelText}</button>
                    <button data-modal-toggle="defaultModal" type="button" className="bg-primary text-primary-foreground hover:bg-primary/90 focus:ring-4 focus:outline-none focus:ring-ring/50 font-medium rounded-lg text-sm px-5 py-2.5 text-center bg-primary hover:bg-primary focus:ring-ring/50" onClick={onAccept}>{acceptText}</button>
                    <i className="fa-solid fa-trash text-destructive fa-xl" onClick={onDelete}/>
                </div>
            </div>
        </div>
    </div>, document.getElementById('modal') as Element):<div></div>
}
