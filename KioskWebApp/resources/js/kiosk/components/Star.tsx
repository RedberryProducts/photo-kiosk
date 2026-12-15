import type { CSSProperties } from 'react';

interface Props {
    box: number;
    scale: number;
    color: string;
    className: string;
    style?: CSSProperties;
}

// Outlined doodle star; the design sizes it by box and scales one shared path.
export function Star({ box, scale, color, className, style }: Props) {
    return (
        <svg
            aria-hidden="true"
            width={box}
            height={box}
            viewBox={`0 0 ${box} ${box}`}
            className={`pointer-events-none absolute z-4 overflow-visible ${className}`}
            style={style}
        >
            <g fill="none" stroke={color} strokeWidth="3.5" strokeLinecap="round" strokeLinejoin="round">
                <path
                    d="M30,4 L36,22 L56,22 L40,34 L46,54 L30,42 L13,54 L19,34 L3,22 L24,22 Z"
                    transform={`scale(${scale})`}
                />
            </g>
        </svg>
    );
}
