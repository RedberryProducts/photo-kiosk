import type { CSSProperties, ReactNode } from 'react';

interface Props {
    // Position and entrance go on the wrapper, so the entrance's opacity never replaces the ink's 0.88.
    className: string;
    inkClassName: string;
    style?: CSSProperties;
    children: ReactNode;
}

export function Stamp({ className, inkClassName, style, children }: Props) {
    return (
        <span aria-hidden="true" className={`absolute z-4 ${className}`} style={style}>
            <span
                className={`block border-4 border-smash px-3 pt-2 pb-1 font-dirt leading-none text-smash opacity-88 outline-2 outline-offset-4 outline-smash ${inkClassName}`}
            >
                {children}
            </span>
        </span>
    );
}
