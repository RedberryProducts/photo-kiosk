import type { ButtonHTMLAttributes } from 'react';

import type { TornLetter } from './shapes';

const TONES = {
    ink: 'bg-ink text-tape',
    smash: 'bg-smash text-ink',
    paper: 'bg-paper text-ink',
    tape: 'bg-tape text-ink',
} as const;

// Every torn button in the design shares these; underline is the focus mark because clip-path cuts off outlines.
const BUTTON =
    'inline-flex min-h-[66px] cursor-pointer items-center justify-center px-8 pt-3 pb-2 font-display text-[30px] outline-none focus-visible:underline focus-visible:decoration-4 focus-visible:underline-offset-4';

// Typography shared by the design's torn speech labels.
export const SPEECH = 'font-display leading-[1.08] uppercase';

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

interface LettersProps {
    words: TornLetter[][];
    label: string;
    padding: string;
    className: string;
    // Per-letter entrance, staggered like the design: delay = start + index * step seconds.
    motion?: { className: string; start: number; step: number };
}

// Ransom-note headline: every letter is its own torn scrap.
export function TornLetters({ words, label, padding, className, motion }: LettersProps) {
    let index = 0;

    return (
        <div role="heading" aria-level={1} aria-label={label} className={`flex flex-wrap items-center ${className}`}>
            {words.map((word, i) => (
                <span key={i} aria-hidden="true" className="inline-flex items-center gap-[3px] whitespace-nowrap">
                    {word.map((letter, j) => {
                        const scrap = (
                            <span
                                key={j}
                                className={`inline-block leading-none ${letter.font}`}
                                style={{
                                    background: letter.bg,
                                    color: letter.fg,
                                    fontSize: letter.size,
                                    padding,
                                    transform: `rotate(${letter.rotate}deg) translateY(${letter.y}px)`,
                                    clipPath: letter.shape,
                                }}
                            >
                                {letter.char}
                            </span>
                        );

                        if (!motion) {
                            return scrap;
                        }

                        // A wrapper, so the entrance transform does not replace the letter's own tilt.
                        const delay = motion.start + index++ * motion.step;

                        return (
                            <span
                                key={j}
                                className={`flex ${motion.className}`}
                                style={{ animationDelay: `${delay.toFixed(2)}s` }}
                            >
                                {scrap}
                            </span>
                        );
                    })}
                </span>
            ))}
        </div>
    );
}
