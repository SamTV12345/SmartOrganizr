import { FC, ReactNode } from "react";

type AccordeonType = {
    children: ReactNode;
    keyNum: string;
};

export const Accordeon: FC<AccordeonType> = ({ children, keyNum }) => (
    <div className="bg-card mt-4 w-full rounded-2xl border p-4 sm:p-5" key={keyNum}>
        {children}
    </div>
);
