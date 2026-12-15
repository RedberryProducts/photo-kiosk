import type { ButtonHTMLAttributes } from 'react';

const TONES = {
    ink: 'bg-ink text-tape',
    smash: 'bg-smash text-ink',
    paper: 'bg-paper text-ink',
    tape: 'bg-tape text-ink',
} as const;

// Every torn button in the design shares these; underline is the focus mark because clip-path cuts off outlines.
const BUTTON =
    'inline-flex min-h-[66px] cursor-pointer items-center justify-center px-8 pt-3 pb-2 font-display text-[30px] outline-none focus-visible:underline focus-visible:decoration-4 focus-visible:underline-offset-4';

interface Props extends ButtonHTMLAttributes<HTMLElement> {
    tone: keyof typeof TONES;
    shape: string;
    as?: 'span' | 'p' | 'div' | 'button';
}

export function TornLabel({ tone, shape, as: Tag = 'span', className = '', style, ...rest }: Props) {
    const button = Tag === 'button';

    return (
        <Tag
            type={button ? 'button' : undefined}
            className={`${TONES[tone]} ${button ? BUTTON : ''} ${className}`}
            style={{ clipPath: shape, ...style }}
            {...rest}
        />
    );
}
