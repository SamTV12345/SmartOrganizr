import type { ReactNode } from "react"

export const ToolbarButton = ({ label, onClick, children }: { label: string; onClick: () => void; children: ReactNode }) => (
    <button
        type="button"
        title={label}
        aria-label={label}
        onClick={onClick}
        className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-md hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
        {children}
    </button>
)
