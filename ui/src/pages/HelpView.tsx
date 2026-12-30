import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { INSTRUMENTS } from "@/src/instruments/instruments";

const GROUPS = ["woodwind", "brass"] as const;

export const HelpView = () => {
    const { t } = useTranslation();
    return (
        <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <div>
                <h1 className="text-3xl font-bold md:text-4xl">{t("help.instruments")}</h1>
                <p className="text-muted-foreground text-sm">{t("help.instrumentsHint")}</p>
            </div>
            <Link to="/help/scales" className="hover:bg-accent bg-card block rounded-md border p-3">
                <span className="block font-medium">{t("scales.title")}</span>
                <span className="text-muted-foreground block text-sm">{t("scales.hint")}</span>
            </Link>
            {GROUPS.map((group) => (
                <Card key={group}>
                    <CardHeader>
                        <CardTitle>{t(`help.${group}`)}</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <ul className="grid gap-2 sm:grid-cols-2">
                            {INSTRUMENTS.filter((i) => i.group === group).map((instrument) => (
                                <li key={instrument.id}>
                                    <Link
                                        to={`/help/instruments/${instrument.id}`}
                                        className="hover:bg-accent block h-full rounded-md border p-3"
                                    >
                                        <span className="block font-medium">
                                            {t(`help.instrument.${instrument.id}.name`)}
                                        </span>
                                        <span className="text-muted-foreground block text-sm">
                                            {t(`help.instrument.${instrument.id}.info`)}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </CardContent>
                </Card>
            ))}
        </div>
    );
};
