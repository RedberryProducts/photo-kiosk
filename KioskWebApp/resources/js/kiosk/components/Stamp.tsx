import type { ReactNode } from 'react';

export function Stamp({ className = '', children }: { className?: string; children: ReactNode }) {
    return (
        <span
            aria-hidden="true"
            className={`absolute z-4 border-4 border-smash px-3 pt-2 pb-1 font-dirt leading-none text-smash opacity-88 outline-2 outline-offset-4 outline-smash ${className}`}
        >
            {children}
        </span>
    );
}
