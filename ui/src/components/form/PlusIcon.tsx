import { FC } from "react";
import { Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";

type PlusIconProp = {
    onClick: () => void;
};

export const PlusIcon: FC<PlusIconProp> = ({ onClick }) => {
    const { t } = useTranslation();
    return (
        <div className="mb-5 flex justify-end">
            <Button onClick={onClick}>
                <Plus /> {t("sheets.add")}
            </Button>
        </div>
    );
};
