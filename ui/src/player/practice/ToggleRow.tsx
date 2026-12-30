import { Button } from "@/components/ui/button"

type Props<T> = { label: string; value: T; options: { value: T; label: string }[]; onChange: (value: T) => void }

export const ToggleRow = <T extends string>({ label, value, options, onChange }: Props<T>) => (
    <div className="flex gap-1" role="group" aria-label={label}>
        {options.map((option) => (
            <Button
                key={option.value}
                size="lg"
                className="flex-1 px-2"
                variant={option.value === value ? "default" : "outline"}
                aria-pressed={option.value === value}
                onClick={() => onChange(option.value)}
            >
                {option.label}
            </Button>
        ))}
    </div>
)
