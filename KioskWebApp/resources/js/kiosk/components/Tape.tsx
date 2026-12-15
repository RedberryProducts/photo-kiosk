import type { CSSProperties } from 'react';

interface Props {
    shape: string;
    className?: string;
    style?: CSSProperties;
}

export function Tape({ shape, className = '', style }: Props) {
    return (
        <div
            aria-hidden="true"
            className={`absolute z-3 bg-[rgba(236,226,196,0.9)] ${className}`}
            style={{ clipPath: shape, ...style }}
        />
    );
}
