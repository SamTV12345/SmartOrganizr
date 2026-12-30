import { FC, ReactNode, useId, useState } from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "@/src/lib/utils";

type AccordeonType = {
    headerChildren?: ReactNode;
    children: ReactNode;
    title: string;
    first?: boolean;
};

export const AccordeonItem: FC<AccordeonType> = ({ children, headerChildren, title, first }) => {
    const [open, setOpen] = useState(false);
    const id = useId();
    return (
        <div className={cn(!first && "border-t")}>
            <h3>
                <button
                    type="button"
                    className="focus-visible:ring-ring flex min-h-12 w-full cursor-pointer items-center justify-between gap-3 text-left font-semibold outline-none focus-visible:ring-2"
                    aria-expanded={open}
                    aria-controls={id}
                    onClick={() => setOpen(!open)}
                >
                    <span>{title}</span>
                    {headerChildren}
                    <ChevronDown className={cn("size-5 shrink-0", open && "rotate-180")} />
                </button>
            </h3>
            <div id={id} hidden={!open} className="pb-4">
                {children}
            </div>
        </div>
    );
};
