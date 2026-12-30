import {Fragment} from "react";
import {useTranslation} from "react-i18next";
import {$api} from "@/src/api/client";
import {useAppDispatch} from "../store/hooks";
import {ConcertYear} from "../components/ConcertYear";
import {ConcertItem} from "../components/ConcertItem";
import {setOpenAddModal} from "../ModalSlice";
import {AddConcertModal} from "../components/modals/AddConcertModal";
import {PlusIcon} from "../components/form/PlusIcon";

export const ConcertView = () => {
    const {t} = useTranslation()
    const dispatch = useAppDispatch()
    const {data: concerts} = $api.useQuery("get", "/v1/concerts")
    let currentYear = 0

    return <div>
        <AddConcertModal/>
        <PlusIcon onClick={() => dispatch(setOpenAddModal(true))}/>
        {concerts?.length === 0 && <p className="text-muted-foreground py-8 text-center">{t("sheets.emptyConcerts")}</p>}
        {(concerts ?? []).map((c) => {
            const year = new Date(c.dueDate).getFullYear()
            const showYearHeading = year !== currentYear
            currentYear = year
            return <Fragment key={c.id}>
                {showYearHeading && <ConcertYear year={year} keyNum={c.id + "year"}/>}
                <ConcertItem concert={c} keyNum={c.id}/>
            </Fragment>
        })}
    </div>
}
