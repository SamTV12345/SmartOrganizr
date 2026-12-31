import {FC} from "react";

interface ConcertYearProps {
    year: number,
    keyNum: string
}

export const ConcertYear: FC<ConcertYearProps> = ({year, keyNum}) => {
    return <h2 className="mt-6 text-2xl font-bold" key={keyNum + "heading"}>{year}</h2>
}
