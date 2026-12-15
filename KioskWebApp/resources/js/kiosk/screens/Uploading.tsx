import { Mascot } from '@/kiosk/components/Mascot';
import { UPLOADING_BAR, UPLOADING_SPEECH } from '@/kiosk/components/shapes';
import { SPEECH, TornLabel } from '@/kiosk/components/TornLabel';

const DEBRIS = [
    'M340,220 l18,10 l-6,16 z',
    'M920,260 l-16,12 l4,18 z',
    'M300,440 l14,-8 l6,16 z',
    'M960,470 l18,6 l-10,14 z',
    'M420,150 l10,14 l-14,4 z',
    'M860,160 l-12,12 l16,6 z',
];

// Inner width of the hand-drawn bar outline (520 minus the 4px inset on each side).
const BAR_WIDTH = 512;

export function Uploading({ progress }: { progress: number }) {
    return (
        <>
            <svg
                aria-hidden="true"
                width="1280"
                height="1024"
                viewBox="0 0 1280 1024"
                className="pointer-events-none absolute top-0 left-0 z-4 overflow-visible"
            >
                {DEBRIS.map((d) => (
                    <path key={d} d={d} fill="#111111" />
                ))}
            </svg>
            <div className="absolute top-[140px] right-0 left-0 z-3 flex flex-col items-center gap-[26px]">
                <div className="relative h-[420px] w-[420px]">
                    <div className="absolute top-0 left-0 z-2">
                        <Mascot mood="dizzy" size={420} />
                    </div>
                </div>
                <TornLabel
                    tone="ink"
                    shape={UPLOADING_SPEECH}
                    className={`rotate-[-1.5deg] px-6 pt-[14px] pb-[10px] text-[48px] ${SPEECH}`}
                >
                    Sweeping up the pieces…
                </TornLabel>
                <div
                    role="progressbar"
                    aria-label="Upload progress"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={Math.round(progress * 100)}
                    className="relative mt-2 h-[34px] w-[520px]"
                >
                    <div
                        className="absolute top-[4px] left-[4px] h-[26px] bg-smash"
                        style={{ width: Math.round(BAR_WIDTH * progress), clipPath: UPLOADING_BAR }}
                    />
                    <svg
                        aria-hidden="true"
                        width="528"
                        height="40"
                        viewBox="0 0 528 40"
                        className="absolute top-[-3px] left-[-4px] overflow-visible"
                    >
                        <path
                            d="M4,6 Q140,1 262,4 T524,5 Q527,20 523,35 Q300,39 150,36 T5,36 Q2,20 6,3"
                            fill="none"
                            stroke="#111111"
                            strokeWidth="3.5"
                            strokeLinecap="round"
                        />
                    </svg>
                </div>
                <span className="font-type text-[16px]">uploading your photo…</span>
            </div>
            <span className="absolute top-[850px] left-[880px] z-4 rotate-[-6deg] font-marker text-[28px] leading-[1.1]">
                don’t walk away yet!
            </span>
        </>
    );
}
