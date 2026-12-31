import { FC } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";

type TrashIconProps = {
    label: string;
    onClick: () => void;
};

export const TrashIcon: FC<TrashIconProps> = ({ label, onClick }) => (
    <Button type="button" variant="ghost" size="icon" className="text-destructive" aria-label={label} title={label} onClick={onClick}>
        <Trash2 />
    </Button>
);
