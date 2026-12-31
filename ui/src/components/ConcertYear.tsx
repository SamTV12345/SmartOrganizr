import {FC} from "react";
import {useTranslation} from "react-i18next";

interface ConcertYearProps {
    year: number,
    keyNum: string
}

export const ConcertYear: FC<ConcertYearProps> = ({year, keyNum}) => {
    const {t} = useTranslation()

    return <h2 className="mt-6 text-2xl font-bold" key={keyNum + "heading"}>{t('year')} {year}</h2>
}
