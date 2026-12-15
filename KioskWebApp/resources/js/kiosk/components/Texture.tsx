import { useId, type CSSProperties } from 'react';

export const HALFTONE: CSSProperties = {
    backgroundImage: 'radial-gradient(#111111 32%, transparent 35%)',
    backgroundSize: '14px 14px',
    WebkitMaskImage: 'radial-gradient(circle at 100% 100%, #000 0%, transparent 72%)',
    maskImage: 'radial-gradient(circle at 100% 100%, #000 0%, transparent 72%)',
    opacity: 0.22,
};

// The only place using SVG feTurbulence grain, so it can be swapped for a PNG if the Pi is too slow.
// Each design screen uses its own xerox seed.
export function Texture({ seed }: { seed: number }) {
    const id = useId().replace(/[^a-zA-Z0-9_-]/g, '');

    return (
        <>
            <div aria-hidden="true" className="absolute inset-0 shadow-[inset_0_0_140px_rgba(60,40,0,0.35)]" />
            <div aria-hidden="true" className="absolute right-0 bottom-0 h-[420px] w-[520px]" style={HALFTONE} />
            <div aria-hidden="true" className="absolute top-0 left-0 h-[300px] w-[360px] rotate-180" style={HALFTONE} />
            <svg
                aria-hidden="true"
                width="100%"
                height="100%"
                className="pointer-events-none absolute inset-0 z-6 opacity-60 mix-blend-multiply"
            >
                <filter id={`${id}xerox`} x="0" y="0" width="100%" height="100%">
                    <feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves={3} seed={seed} />
                    <feColorMatrix type="matrix" values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  9 0 0 0 -6.1" />
                </filter>
                <rect width="100%" height="100%" filter={`url(#${id}xerox)`} />
                <filter id={`${id}blot`} x="0" y="0" width="100%" height="100%">
                    <feTurbulence type="fractalNoise" baseFrequency="0.012" numOctaves={2} seed={3} />
                    <feColorMatrix type="matrix" values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  4 0 0 0 -2.6" />
                </filter>
                <rect width="100%" height="100%" filter={`url(#${id}blot)`} opacity="0.25" />
            </svg>
        </>
    );
}
