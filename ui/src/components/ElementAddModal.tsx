import {useAppDispatch, useAppSelector} from "../store/hooks";
import {setElementType} from "../ElementCreateSlice";
import {CreateFolder} from "./CreateFolder";
import {CreateNote} from "./CreateNote";
import {useTranslation} from "react-i18next";

export const ElementAddModal = ()=>{
    const type = useAppSelector(state=>state.elementReducer.type)
    const dispatch = useAppDispatch()
    const {t} = useTranslation()

    return <div className="grid grid-cols-2">
        <h2 className="col-span-2 text-center text-xl">{t('type')}</h2>
        <div className="flex items-center pl-4 rounded border border-border ">
            <input id="bordered-radio-1" type="radio" value="" name="bordered-radio" checked={type==='Folder'} onChange={()=>dispatch(setElementType('Folder'))}
                   className="w-4 h-4 text-accentDark bg-muted border-border focus:ring-ring/50 focus:ring-2 "/>
                <label htmlFor="bordered-radio-1"
                       className="py-4 ml-2 w-full text-sm font-medium text-foreground ">{t('folder')}</label>
        </div>
        <div className="flex items-center pl-4 rounded border border-border ">
            <input checked={type==='Note'} id="bordered-radio-2" type="radio" value="" name="bordered-radio" onChange={()=>dispatch(setElementType('Note'))}
                   className="w-4 h-4 text-accentDark bg-muted border-border focus:ring-ring/50 focus:ring-2 "/>
                <label htmlFor="bordered-radio-2"
                       className="py-4 ml-2 w-full text-sm font-medium text-foreground ">{t('note')}</label>
        </div>
        {type==='Folder'&&<CreateFolder/>}
        {type==='Note'&&<CreateNote/>}
    </div>
}