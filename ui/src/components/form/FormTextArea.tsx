import React, {FC} from "react";

type FormTextAreaProps = {
    onBlur?: (value: React.FocusEvent<HTMLTextAreaElement>) => void,
    onChange: (value: string) => void,
    value: string,
}

export const FormTextArea:FC<FormTextAreaProps> = ({onBlur, onChange, value}) => {
    return<textarea  onBlur={onBlur} value={value}
    className={"border text-sm rounded-lg block w-full p-2.5 bg-popover border-border placeholder:text-muted-foreground text-foreground focus:ring-ring/50 focus:border-ring"}
    onChange={(v)=>onChange(v.target.value)}/>
}