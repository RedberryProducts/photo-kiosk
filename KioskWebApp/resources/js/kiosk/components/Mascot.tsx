import { useId } from 'react';

import type { Mood } from '@/kiosk/machine';

interface Face {
    fill: string;
    shine: string;
    line: string;
}

// Ported verbatim from design-source/Mascot.dc.html (Hammy only).
const FACES: Record<Mood, Face> = {
    sleepy: { fill: '', shine: '', line: 'M-34,-4 q10,8 20,0 M14,-4 q10,8 20,0 M-8,24 q8,5 16,0' },
    excited: {
        fill: 'M-35,-4 a11,11 0 1,0 22,0 a11,11 0 1,0 -22,0 M13,-4 a11,11 0 1,0 22,0 a11,11 0 1,0 -22,0 M-18,16 L18,16 Q18,38 0,38 Q-18,38 -18,16 Z',
        shine: 'M-24,-8 a4,4 0 1,0 8,0 a4,4 0 1,0 -8,0 M24,-8 a4,4 0 1,0 8,0 a4,4 0 1,0 -8,0 ',
        line: '',
    },
    shocked: {
        fill: 'M-32,-4 a8,8 0 1,0 16,0 a8,8 0 1,0 -16,0 M16,-4 a8,8 0 1,0 16,0 a8,8 0 1,0 -16,0 M-9,26 a9,12 0 1,0 18,0 a9,12 0 1,0 -18,0 ',
        shine: 'M-24,-7 a3,3 0 1,0 6,0 a3,3 0 1,0 -6,0 M24,-7 a3,3 0 1,0 6,0 a3,3 0 1,0 -6,0 ',
        line: 'M-36,-22 q12,-8 22,-2 M14,-24 q12,-6 22,2',
    },
    focus: {
        fill: 'M-29,-2 a7,7 0 1,0 14,0 a7,7 0 1,0 -14,0 M15,-2 a7,7 0 1,0 14,0 a7,7 0 1,0 -14,0 ',
        shine: '',
        line: 'M-34,-18 L-12,-12 M34,-18 L12,-12 M-14,24 L14,24',
    },
    cheer: {
        fill: 'M-22,14 L22,14 Q22,40 0,40 Q-22,40 -22,14 Z',
        shine: '',
        line: 'M-34,0 q10,-12 20,0 M14,0 q10,-12 20,0',
    },
    dizzy: {
        fill: '',
        shine: '',
        line: 'M-32,-12 l14,14 M-18,-12 l-14,14 M18,-12 l14,14 M32,-12 l-14,14 M-14,26 q7,-6 14,0 q7,6 14,0',
    },
    wink: {
        fill: 'M15,-4 a9,9 0 1,0 18,0 a9,9 0 1,0 -18,0 ',
        shine: 'M24,-7 a3,3 0 1,0 6,0 a3,3 0 1,0 -6,0 ',
        line: 'M-34,-2 q10,6 20,0 M-12,22 q14,10 26,-4',
    },
};

const EXTRA: Record<Mood, string> = {
    sleepy: 'z z',
    excited: '!',
    shocked: '?!',
    focus: '3',
    cheer: '★',
    dizzy: '…',
    wink: '↘',
};

const HANDLE = 'M116,122 H126 Q136,122 136,132 V222 Q136,232 126,232 H116 Q106,232 106,222 V132 Q106,122 116,122 Z';
const HEAD = 'M42,40 H184 Q198,40 198,54 V112 Q198,126 184,126 H42 Q28,126 28,112 V54 Q28,40 42,40 Z';
const ARMS = 'M106,154 q-30,4 -42,-20 M136,154 q30,-2 40,22';

interface Props {
    mood: Mood;
    size: number;
    ink?: string;
}

export function Mascot({ mood, size, ink = '#111111' }: Props) {
    // Unique ids so several mascots on one page never share filter or clip references.
    const id = useId().replace(/[^a-zA-Z0-9_-]/g, '');
    const grain = `${id}grain`;
    const dots = `${id}dots`;
    const dotsDense = `${id}dotsDense`;
    const cHead = `${id}cHead`;
    const cHandle = `${id}cHandle`;
    const face = FACES[mood];

    return (
        <div className="relative font-sans" style={{ width: size, height: size }}>
            <svg width="0" height="0" className="absolute" aria-hidden="true">
                <defs>
                    <filter id={grain} x="0" y="0" width="100%" height="100%">
                        <feTurbulence type="fractalNoise" baseFrequency="1.5" numOctaves={2} seed={7} result="n" />
                        <feColorMatrix in="n" type="saturate" values="0" result="g" />
                        <feComponentTransfer in="g" result="d">
                            <feFuncR type="discrete" tableValues="0.42 0.8 1 1 1 1 1" />
                            <feFuncG type="discrete" tableValues="0.42 0.8 1 1 1 1 1" />
                            <feFuncB type="discrete" tableValues="0.42 0.8 1 1 1 1 1" />
                        </feComponentTransfer>
                        <feBlend in="SourceGraphic" in2="d" mode="multiply" result="m" />
                        <feComposite in="m" in2="SourceGraphic" operator="in" />
                    </filter>
                    <pattern id={dots} width="5" height="5" patternUnits="userSpaceOnUse">
                        <circle cx="1.5" cy="1.5" r="1.15" fill="#000" fillOpacity="0.34" />
                    </pattern>
                    <pattern id={dotsDense} width="3" height="3" patternUnits="userSpaceOnUse">
                        <circle cx="1" cy="1" r="0.95" fill="#000" fillOpacity="0.42" />
                    </pattern>
                    <clipPath id={cHead}>
                        <rect x="28" y="40" width="170" height="86" rx="14" />
                    </clipPath>
                    <clipPath id={cHandle}>
                        <rect x="106" y="122" width="30" height="110" rx="10" />
                    </clipPath>
                </defs>
            </svg>
            <svg viewBox="0 0 240 240" width="100%" height="100%" role="img" aria-label={`Hammy looking ${mood}`}>
                <g filter={`url(#${grain})`}>
                    <path d={HANDLE} fill="#C98A4B" />
                    <rect
                        x="121"
                        y="122"
                        width="16"
                        height="110"
                        fill={`url(#${dots})`}
                        clipPath={`url(#${cHandle})`}
                    />
                    <path
                        d="M113,134 q5,40 -1,92 M121,128 q-4,46 1,98 M129,136 q3,30 -1,86"
                        fill="none"
                        stroke="#8A5A2B"
                        strokeWidth="1.6"
                        strokeLinecap="round"
                        clipPath={`url(#${cHandle})`}
                    />
                    <path
                        d={HANDLE}
                        fill="none"
                        stroke={`url(#${dotsDense})`}
                        strokeWidth="8"
                        clipPath={`url(#${cHandle})`}
                    />
                    <path d="M196,52 q32,4 24,46 q-8,-22 -24,-20 z" fill="#A9A9A2" />
                    <path d="M204,56 q16,8 14,30" fill="none" stroke={`url(#${dots})`} strokeWidth="8" />
                    <path d={HEAD} fill="#C4C4BD" />
                    <rect x="28" y="96" width="170" height="34" fill={`url(#${dots})`} clipPath={`url(#${cHead})`} />
                    <rect x="28" y="40" width="24" height="86" fill="#8F8F88" clipPath={`url(#${cHead})`} />
                    <rect x="28" y="40" width="24" height="86" fill={`url(#${dots})`} clipPath={`url(#${cHead})`} />
                    <path
                        d={HEAD}
                        fill="none"
                        stroke={`url(#${dotsDense})`}
                        strokeWidth="16"
                        clipPath={`url(#${cHead})`}
                    />
                    <path
                        d="M96.0,176.0 L146.0,176.0 L149.0,182.0 L144.8,188.0 L149.0,194.0 L96.0,194.0 L93.0,188.0 L97.2,182.0 L93.0,176.0 Z"
                        fill="#F8E655"
                        transform="rotate(-8 121 185)"
                    />
                </g>
                <path
                    d="M60,50 H182"
                    fill="none"
                    stroke="#FFFFFF"
                    strokeOpacity="0.55"
                    strokeWidth="4"
                    strokeLinecap="round"
                />
                <path
                    d="M188,58 V80"
                    fill="none"
                    stroke="#FFFFFF"
                    strokeOpacity="0.4"
                    strokeWidth="3"
                    strokeLinecap="round"
                />
                <text
                    x="101"
                    y="189"
                    fontFamily="Anton, sans-serif"
                    fontSize="9"
                    fill="#111"
                    transform="rotate(-8 121 185)"
                >
                    SMASH
                </text>
                <path d={ARMS} fill="none" stroke="#111111" strokeWidth="10" strokeLinecap="round" />
                <path d={ARMS} fill="none" stroke="#F2F2F2" strokeWidth="6" strokeLinecap="round" />
                <g transform="translate(112,82)">
                    <path d={face.fill} fill="#111111" />
                    <path d={face.shine} fill="#ffffff" />
                    <path
                        d={face.line}
                        fill="none"
                        stroke="#111111"
                        strokeWidth="5"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </g>
                <text x="196" y="34" fontFamily="Anton, sans-serif" fontSize="30" fill={ink}>
                    {EXTRA[mood]}
                </text>
            </svg>
        </div>
    );
}
