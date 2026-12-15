import type { CSSProperties, KeyboardEvent } from 'react';

import { Mascot } from '@/kiosk/components/Mascot';
import {
    IDLE_CRACK,
    IDLE_CTA,
    IDLE_FLY,
    IDLE_HEADLINE,
    IDLE_LEDE,
    IDLE_PATCH_TAPE,
    IDLE_TAPE,
    IDLE_WAKE,
    IDLE_ZZ,
} from '@/kiosk/components/shapes';
import { Stamp } from '@/kiosk/components/Stamp';
import { Star } from '@/kiosk/components/Star';
import { Tape } from '@/kiosk/components/Tape';
import { SPEECH, TornLabel, TornLetters } from '@/kiosk/components/TornLabel';

interface Props {
    tagline: string;
    onStart: () => void;
}

// The stamp cracks the glass, then tape patches it (Motion1Idle).
const PATCHES = [
    { left: 520, top: 520, delay: '5.6s', className: 'h-[36px] w-[160px] rotate-[-30deg]' },
    { left: 640, top: 680, delay: '5.85s', className: 'h-[36px] w-[160px] rotate-[24deg]' },
    { left: 380, top: 720, delay: '6.1s', className: 'h-[34px] w-[140px] rotate-[-8deg]' },
];

const delay = (seconds: string): CSSProperties => ({ animationDelay: seconds });

export function Idle({ tagline, onStart }: Props) {
    const onKeyDown = (event: KeyboardEvent) => {
        if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            onStart();
        }
    };

    return (
        <div
            role="button"
            tabIndex={0}
            aria-label="Tap anywhere to start"
            className="absolute inset-0 block outline-none"
            onClick={onStart}
            onKeyDown={onKeyDown}
        >
            {IDLE_FLY.map((scrap) => (
                <div
                    key={scrap.shape}
                    aria-hidden="true"
                    className="k-motion-only k-fly absolute z-1"
                    style={
                        {
                            left: scrap.left,
                            top: scrap.top,
                            animationDelay: scrap.delay,
                            '--fx': scrap.fx,
                            '--fy': scrap.fy,
                            '--r': scrap.r,
                        } as CSSProperties
                    }
                >
                    <div
                        style={{
                            width: scrap.width,
                            height: scrap.height,
                            background: scrap.bg,
                            transform: `rotate(${scrap.rotate}deg)`,
                            clipPath: scrap.shape,
                        }}
                    />
                </div>
            ))}
            <div className="absolute top-[190px] left-[64px] flex w-[780px] flex-col items-start gap-[6px]">
                <div className="k-boil flex flex-col items-start gap-[6px]">
                    <TornLetters
                        words={IDLE_HEADLINE[0]}
                        label="WHAT’S YOUR"
                        padding="5px 8px 2px"
                        className="gap-x-[25px] gap-y-[9px]"
                        motion={{ className: 'k-slap8 k-loop', start: 0.5, step: 0.1 }}
                    />
                    <TornLetters
                        words={IDLE_HEADLINE[1]}
                        label="BIG BREAK?"
                        padding="6px 9px 2px"
                        className="ml-[26px] gap-x-[29px] gap-y-[11px]"
                        motion={{ className: 'k-slap8 k-loop', start: 1.6, step: 0.1 }}
                    />
                </div>
                <TornLabel
                    as="p"
                    tone="paper"
                    shape={IDLE_LEDE}
                    className="k-pop8 k-loop mt-[18px] box-content w-[540px] rotate-[-1deg] px-4 py-3 font-type text-[23px] leading-[1.45]"
                    style={delay('2.4s')}
                >
                    Strike a pose, smash it into a photo, take it home on your phone.
                </TornLabel>
                <div className="k-blink mt-[22px] flex">
                    <TornLabel
                        tone="smash"
                        shape={IDLE_CTA}
                        className={`k-pop8 k-loop rotate-[-2deg] px-4 pt-[10px] pb-[6px] text-[32px] ${SPEECH}`}
                        style={delay('2.8s')}
                    >
                        Tap anywhere to start
                    </TornLabel>
                </div>
            </div>
            <Tape shape={IDLE_TAPE} className="top-[186px] left-[56px] h-[28px] w-[100px] rotate-[-18deg]" />
            <Stamp
                className="k-stamp8 k-loop top-[760px] left-[560px]"
                inkClassName="rotate-[-12deg] text-[34px]"
                style={delay('4.8s')}
            >
                SMASH IT!
            </Stamp>
            <TornLabel
                tone="ink"
                shape={IDLE_WAKE}
                className={`k-pop8 k-loop absolute top-[190px] right-[150px] z-3 rotate-[2deg] px-[14px] pt-2 pb-[6px] text-[28px] ${SPEECH}`}
                style={delay('1.2s')}
            >
                zzz… tap to wake me
            </TornLabel>
            <div className="k-breathe absolute top-[270px] right-[50px] z-2">
                <Mascot mood="sleepy" size={440} />
            </div>
            {IDLE_ZZ.map((z) => (
                <div
                    key={z.shape}
                    aria-hidden="true"
                    className="k-motion-only k-zz absolute z-4"
                    style={{ left: z.left, top: z.top, animationDelay: z.delay }}
                >
                    <span
                        className="inline-block bg-paper px-[10px] pt-1 font-display"
                        style={{ fontSize: z.size, clipPath: z.shape }}
                    >
                        z
                    </span>
                </div>
            ))}
            <span
                className="k-pop8 k-loop absolute top-[740px] left-[880px] z-4 rotate-[-5deg] font-marker text-[28px] leading-[1.1]"
                style={delay('3.2s')}
            >
                (shh… it’s napping)
            </span>
            <Star
                box={60}
                scale={1}
                color="#111111"
                className="k-pop8 k-loop top-[640px] left-[1170px]"
                style={delay('3.4s')}
            />
            <Star
                box={42}
                scale={0.7}
                color="#FF3C1F"
                className="k-pop8 k-loop top-[200px] left-[760px]"
                style={delay('3.6s')}
            />
            <svg
                aria-hidden="true"
                width="1280"
                height="1024"
                viewBox="0 0 1280 1024"
                className="k-motion-only k-crack8 pointer-events-none absolute inset-0 z-5"
            >
                <g fill="none" strokeLinecap="round" strokeLinejoin="round">
                    {IDLE_CRACK.map((d) => (
                        <path key={d} d={d} stroke="#111111" strokeWidth="10" />
                    ))}
                    {IDLE_CRACK.map((d) => (
                        <path key={`${d}w`} d={d} stroke="#FFFFFF" strokeWidth="4" />
                    ))}
                </g>
            </svg>
            {PATCHES.map((patch) => (
                <div
                    key={patch.delay}
                    className="k-motion-only k-pop8 k-loop absolute z-7"
                    style={{ left: patch.left, top: patch.top, animationDelay: patch.delay }}
                >
                    <Tape shape={IDLE_PATCH_TAPE} className={`top-0 left-0 ${patch.className}`} />
                </div>
            ))}
            <span className="absolute bottom-[40px] left-[72px] font-type text-[17px]">{tagline}</span>
        </div>
    );
}
