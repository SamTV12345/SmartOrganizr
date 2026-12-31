import {ChangeEvent, FC} from "react";
import {useTranslation} from "react-i18next";

type DropdownProps = {
    value:string | number | readonly string[] | undefined,
    onChange: (e:ChangeEvent<HTMLSelectElement>)=>void,
    children: React.ReactElement|React.ReactElement[]|undefined
}


export const Dropdown:FC<DropdownProps> = ({value,onChange, children})=>{
    const {t} = useTranslation()
    return <select value={value} onChange={onChange} className="bg-card border border-input text-foreground text-sm rounded-lg focus:ring-ring/50 focus:border-ring block w-full p-2.5 dark:bg-popover dark:border-border dark:placeholder-muted-foreground dark:text-white ">
        <option value="" selected disabled hidden>{t("nav.chooseHere")}</option>
        {children}
    </select>
}