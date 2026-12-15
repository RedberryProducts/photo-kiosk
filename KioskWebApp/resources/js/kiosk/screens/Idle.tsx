import type { KeyboardEvent } from 'react';

import { Mascot } from '@/kiosk/components/Mascot';
import { IDLE_CTA, IDLE_HEADLINE, IDLE_LEDE, IDLE_TAPE, IDLE_WAKE } from '@/kiosk/components/shapes';
import { Stamp } from '@/kiosk/components/Stamp';
import { Star } from '@/kiosk/components/Star';
import { Tape } from '@/kiosk/components/Tape';
import { SPEECH, TornLabel, TornLetters } from '@/kiosk/components/TornLabel';

interface Props {
    tagline: string;
    onStart: () => void;
}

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
            <div className="absolute top-[190px] left-[64px] flex w-[780px] flex-col items-start gap-[6px]">
                <TornLetters
                    words={IDLE_HEADLINE[0]}
                    label="WHAT’S YOUR"
                    padding="5px 8px 2px"
                    className="gap-x-[25px] gap-y-[9px]"
                />
                <TornLetters
                    words={IDLE_HEADLINE[1]}
                    label="BIG BREAK?"
                    padding="6px 9px 2px"
                    className="ml-[26px] gap-x-[29px] gap-y-[11px]"
                />
                <TornLabel
                    as="p"
                    tone="paper"
                    shape={IDLE_LEDE}
                    className="mt-[18px] box-content w-[540px] rotate-[-1deg] px-4 py-3 font-type text-[23px] leading-[1.45]"
                >
                    Strike a pose, smash it into a photo, take it home on your phone.
                </TornLabel>
                <TornLabel
                    tone="smash"
                    shape={IDLE_CTA}
                    className={`mt-[22px] rotate-[-2deg] px-4 pt-[10px] pb-[6px] text-[32px] ${SPEECH}`}
                >
                    Tap anywhere to start
                </TornLabel>
            </div>
            <Tape shape={IDLE_TAPE} className="top-[186px] left-[56px] h-[28px] w-[100px] rotate-[-18deg]" />
            <Stamp className="top-[760px] left-[560px] rotate-[-12deg] text-[34px]">SMASH IT!</Stamp>
            <TornLabel
                tone="ink"
                shape={IDLE_WAKE}
                className={`absolute top-[190px] right-[150px] z-3 rotate-[2deg] px-[14px] pt-2 pb-[6px] text-[28px] ${SPEECH}`}
            >
                zzz… tap to wake me
            </TornLabel>
            <div className="absolute top-[270px] right-[50px] z-2">
                <Mascot mood="sleepy" size={440} />
            </div>
            <span className="absolute top-[740px] left-[880px] z-4 rotate-[-5deg] font-marker text-[28px] leading-[1.1]">
                (shh… it’s napping)
            </span>
            <Star box={60} scale={1} color="#111111" className="top-[640px] left-[1170px]" />
            <Star box={42} scale={0.7} color="#FF3C1F" className="top-[200px] left-[760px]" />
            <span className="absolute bottom-[40px] left-[72px] font-type text-[17px]">{tagline}</span>
        </div>
    );
}
