import { Mascot } from '@/kiosk/components/Mascot';
import { PREVIEW_READY, PREVIEW_SPEECH } from '@/kiosk/components/shapes';
import { SPEECH, TornLabel } from '@/kiosk/components/TornLabel';

export function Preview({ onReady }: { onReady: () => void }) {
    return (
        <>
            <div className="absolute bottom-[16px] left-[30px] z-2">
                <Mascot mood="excited" size={260} />
            </div>
            <div className="absolute bottom-[130px] left-[320px] z-3 flex flex-col items-start gap-3">
                <TornLabel
                    tone="ink"
                    shape={PREVIEW_SPEECH}
                    className={`rotate-[-1.5deg] px-[17px] pt-[10px] pb-[7px] text-[34px] ${SPEECH}`}
                >
                    Ooh. Fresh faces. Squeeze in!
                </TornLabel>
                <p className="font-type text-[17px]">Everyone in the frame? Hit ready.</p>
            </div>
            <span className="absolute top-[836px] left-[880px] z-4 rotate-[-8deg] font-marker text-[28px] leading-[1.1]">
                push it →
            </span>
            <TornLabel
                as="button"
                tone="ink"
                shape={PREVIEW_READY}
                className="absolute right-[48px] bottom-[130px] z-3 rotate-[-1.7deg]"
                onClick={onReady}
            >
                I’M READY →
            </TornLabel>
        </>
    );
}
