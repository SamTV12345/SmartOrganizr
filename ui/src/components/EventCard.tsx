import {Card, CardContent, CardDescription, CardHeader, CardTitle} from "@/components/ui/card";
import {convertStatusModelToIcon, EventModel} from "@/src/models/EventModel";
import {useDateFormat} from "@/src/hooks/useDateFormat";
import {splitLink} from "@/src/utils/splitLink";
import {useTranslation} from "react-i18next";

type EventCardProps = {
    event: EventModel
    onClick?: () => void
}

export const EventCard = ({event, onClick}: EventCardProps)=>{
    const icon = convertStatusModelToIcon(event.status)
    // Konzertmeister writes the address of the appointment into the description. The dialog has a button for it.
    const {text} = splitLink(event.description)
    const {t} = useTranslation()
    const {formatDateTime} = useDateFormat()

    return  <Card
        className="h-full cursor-pointer hover:border-primary/40"
        key={event.uid}
        onClick={onClick}
    >
        <CardHeader>
            <CardTitle className="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2">
                <span>{event.summary}</span>
                {icon}
            </CardTitle>
            {text && <CardDescription>{text}</CardDescription>}
        </CardHeader>
        <CardContent>
            <div className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
                {event.location && <>
                    <span className="text-muted-foreground">{t("events.location")}</span>
                    <span className="wrap-anywhere">{event.location}</span>
                </>}
                <span className="text-muted-foreground">{t("events.time")}</span>
                <span>{event.startDate ? formatDateTime(event.startDate) : "-"}</span>
            </div>
        </CardContent>
    </Card>
}
