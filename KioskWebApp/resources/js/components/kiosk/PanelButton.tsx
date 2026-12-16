interface PanelButtonProps {
    onClick: () => void;
    children: React.ReactNode;
    pressed?: boolean;
    disabled?: boolean;
    primary?: boolean;
}

export function PanelButton({ onClick, children, pressed, disabled, primary }: PanelButtonProps) {
    const filled = primary || pressed;
    return (
        <button
            type="button"
            onClick={onClick}
            disabled={disabled}
            aria-pressed={pressed}
            className={`min-h-9 cursor-pointer border px-3 py-2 text-xs font-bold disabled:cursor-default disabled:opacity-40 ${primary ? 'w-full py-3 text-sm' : ''} ${filled ? 'border-[#F8E655] bg-[#F8E655] text-black' : 'border-[#736b31] bg-[#080808] hover:enabled:border-[#F8E655]'}`}
        >
            {children}
        </button>
    );
}
