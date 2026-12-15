import { Mascot } from '@/kiosk/components/Mascot';
import {
    QR_PLACEHOLDER_PATH,
    SHARE_DONE,
    SHARE_FRAME,
    SHARE_HOME,
    SHARE_POINT,
    SHARE_SCAN,
    SHARE_TAPES,
} from '@/kiosk/components/shapes';
import { Stamp } from '@/kiosk/components/Stamp';
import { Star } from '@/kiosk/components/Star';
import { Tape } from '@/kiosk/components/Tape';
import { SPEECH, TornLabel } from '@/kiosk/components/TornLabel';

interface Props {
    secondsLeft: number;
    onDone: () => void;
}

export function Share({ secondsLeft, onDone }: Props) {
    return (
        <>
            <TornLabel
                as="div"
                tone="paper"
                shape={SHARE_FRAME}
                className="absolute top-[150px] left-[96px] z-2 rotate-[-2.5deg] p-[26px]"
            >
                {/* Inline like the design, so the frame keeps the baseline gap under the code. */}
                <svg
                    width="370"
                    height="370"
                    viewBox="0 0 300 300"
                    role="img"
                    aria-label="QR code placeholder linking to the photo download page"
                    className="inline"
                >
                    <path d={QR_PLACEHOLDER_PATH} fill="#111111" />
                </svg>
            </TornLabel>
            <Tape shape={SHARE_TAPES[0]} className="top-[146px] left-[76px] h-[30px] w-[110px] rotate-[-34deg]" />
            <Tape shape={SHARE_TAPES[1]} className="top-[540px] left-[420px] h-[30px] w-[110px] rotate-[-30deg]" />
            <div className="absolute top-[610px] left-[100px] z-3 flex flex-col items-start gap-[10px]">
                <TornLabel
                    tone="smash"
                    shape={SHARE_POINT}
                    className={`rotate-[1deg] px-[13px] pt-2 pb-[5px] text-[26px] ${SPEECH}`}
                >
                    Point your phone camera here
                </TornLabel>
                <span className="font-type text-[14px]">/p/01JF8Z3K4QH2…</span>
            </div>
            <Stamp className="top-[720px] left-[330px] rotate-[-8deg] text-[26px]">NO APP NEEDED</Stamp>
            <div className="absolute top-[170px] left-[510px] z-2">
                <Mascot mood="wink" size={340} />
            </div>
            <svg
                aria-hidden="true"
                width="120"
                height="80"
                viewBox="0 0 120 80"
                className="pointer-events-none absolute top-[440px] left-[480px] z-4 overflow-visible"
            >
                <g fill="none" stroke="#111111" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M110,10 Q60,70 6,50" />
                    <path d="M6,50 l20,-16 M6,50 l22,8" />
                </g>
            </svg>
            <div className="absolute top-[240px] left-[850px] z-3 flex w-[400px] flex-col items-start gap-3">
                <TornLabel
                    tone="ink"
                    shape={SHARE_SCAN}
                    className={`rotate-[-2deg] px-[30px] pt-[18px] pb-3 text-[60px] ${SPEECH}`}
                >
                    Scan me.
                </TornLabel>
                <TornLabel
                    tone="ink"
                    shape={SHARE_HOME}
                    className={`rotate-[1.5deg] px-[30px] pt-[18px] pb-3 text-[60px] ${SPEECH}`}
                >
                    Take it home.
                </TornLabel>
                <p className="mt-[10px] font-type text-[18px] leading-[1.45]">Whatever broke you, is so last year.</p>
            </div>
            <Star box={48} scale={0.8} color="#FF3C1F" className="top-[660px] left-[1170px]" />
            <span className="absolute bottom-[110px] left-[104px] rotate-[-2deg] font-marker text-[24px]">
                back to the start in {secondsLeft} s
            </span>
            <TornLabel
                as="button"
                tone="ink"
                shape={SHARE_DONE}
                className="absolute right-[48px] bottom-[100px] z-3 rotate-[-1.5deg]"
                onClick={onDone}
            >
                DONE ✓
            </TornLabel>
        </>
    );
}
