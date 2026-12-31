import React, { FC, FocusEvent, useId } from "react";
import { Input } from "@/components/ui/input";
import { cn } from "@/src/lib/utils";

type FormInputProps = {
    id: string;
    label: string;
    value?: string | number;
    onChange: (value: string) => void;
    className?: string;
    type?: React.HTMLInputTypeAttribute;
    onBlur?: (value: FocusEvent<HTMLInputElement>) => void;
    onFocus?: (value: FocusEvent<HTMLInputElement>) => void;
};

export const FormInput: FC<FormInputProps> = ({ id, label, value, onChange, className, type, onBlur, onFocus }) => {
    // The same field can be on the page several times, e.g. once per concert.
    const inputId = useId();
    return (
        <div className="min-w-0">
            <label htmlFor={inputId} className="mb-1.5 block font-semibold">
                {label}
            </label>
            <Input
                id={inputId}
                name={id}
                type={type}
                value={value}
                onBlur={onBlur}
                onFocus={onFocus}
                onChange={(event) => onChange(event.target.value)}
                className={cn("h-10", className)}
            />
        </div>
    );
};
