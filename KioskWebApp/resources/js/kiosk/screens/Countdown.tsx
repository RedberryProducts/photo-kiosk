import { Mascot } from '@/kiosk/components/Mascot';
import { COUNTDOWN_SPEECH } from '@/kiosk/components/shapes';
import { SPEECH, TornLabel } from '@/kiosk/components/TornLabel';

const RAYS = [
    'M870,382 L930,382',
    'M840,496 L892,526',
    'M756,580 L787,632',
    'M642,612 L643,672',
    'M528,583 L499,635',
    'M443,501 L392,531',
    'M410,387 L350,388',
    'M438,272 L385,243',
    'M519,186 L488,135',
    'M633,152 L631,92',
    'M748,179 L776,126',
    'M834,259 L885,227',
];

export function Countdown({ count }: { count: 3 | 2 | 1 }) {
    return (
        <>
            <svg
                aria-hidden="true"
                width="1280"
                height="1024"
                viewBox="0 0 1280 1024"
                className="pointer-events-none absolute top-0 left-0 z-4 overflow-visible"
            >
                <g fill="none" stroke="#F8E655" strokeWidth="8" strokeLinecap="round" strokeLinejoin="round">
                    {RAYS.map((d) => (
                        <path key={d} d={d} />
                    ))}
                </g>
            </svg>
            <div className="absolute top-[192px] left-[480px] z-3 flex h-[380px] w-[320px] rotate-[4deg] items-center justify-center">
                <span
                    role="timer"
                    aria-live="assertive"
                    className="font-dirt text-[340px] leading-none text-[rgba(248,230,85,0.22)]"
                    style={{
                        WebkitTextStroke: '7px #F8E655',
                        filter: 'drop-shadow(0 0 1px #111111) drop-shadow(0 3px 0 rgba(17, 17, 17, 0.55))',
                    }}
                >
                    {count}
                </span>
            </div>
            <div className="absolute bottom-[16px] left-[30px] z-2">
                <Mascot mood="focus" size={260} />
            </div>
            <div className="absolute bottom-[150px] left-[320px] z-3">
                <TornLabel
                    tone="ink"
                    shape={COUNTDOWN_SPEECH}
                    className={`rotate-[-1.5deg] px-5 pt-3 pb-2 text-[40px] ${SPEECH}`}
                >
                    3… 2… SMASH!
                </TornLabel>
            </div>
            <span className="absolute right-[56px] bottom-[150px] z-3 rotate-[-4deg] font-marker text-[40px]">
                HOLD THAT FACE!!
            </span>
            <svg
                aria-hidden="true"
                width="330"
                height="14"
                viewBox="0 0 330 14"
                className="pointer-events-none absolute top-[900px] left-[900px] z-4 overflow-visible"
            >
                <polyline
                    points="0,10 10,6 20,10 30,6 40,10 50,6 60,10 70,6 80,10 90,6 100,10 110,6 120,10 130,6 140,10 150,6 160,10 170,6 180,10 190,6 200,10 210,6 220,10 230,6 240,10 250,6 260,10 270,6 280,10 290,6 300,10 310,6 320,10"
                    fill="none"
                    stroke="#111111"
                    strokeWidth="3.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                />
            </svg>
        </>
    );
}
