import { Mascot } from '@/kiosk/components/Mascot';
import {
    REVIEW_FRAME,
    REVIEW_ICONIC,
    REVIEW_KEEP,
    REVIEW_RETAKE,
    REVIEW_RULES,
    REVIEW_TAPES,
} from '@/kiosk/components/shapes';
import { Stamp } from '@/kiosk/components/Stamp';
import { Star } from '@/kiosk/components/Star';
import { Tape } from '@/kiosk/components/Tape';
import { SPEECH, TornLabel } from '@/kiosk/components/TornLabel';

interface Props {
    photoUrl: string | null;
    caption: string;
    failed: boolean;
    onRetake: () => void;
    onKeep: () => void;
}

export function Review({ photoUrl, caption, failed, onRetake, onKeep }: Props) {
    return (
        <>
            <div className="k-drop5 absolute inset-0 z-2">
                <TornLabel
                    as="div"
                    tone="paper"
                    shape={REVIEW_FRAME}
                    className="absolute top-[96px] left-[64px] z-2 flex rotate-[-2deg] flex-col gap-[6px] px-[18px] pt-[18px] pb-[10px]"
                >
                    <div className="flex h-[510px] w-[680px] items-center justify-center bg-plate text-[15px] text-plate-text">
                        {photoUrl ? (
                            <img src={photoUrl} alt="Your photo" className="h-full w-full object-cover" />
                        ) : (
                            'Captured photo'
                        )}
                    </div>
                    <span className="font-marker text-[24px]">{caption}</span>
                </TornLabel>
            </div>
            <Tape
                shape={REVIEW_TAPES[0]}
                style={{ animationDelay: '0.75s' }}
                className="k-pop5 top-[92px] left-[36px] h-[30px] w-[110px] rotate-[-30deg]"
            />
            <Tape
                shape={REVIEW_TAPES[1]}
                style={{ animationDelay: '0.9s' }}
                className="k-pop5 top-[72px] left-[680px] h-[30px] w-[110px] rotate-[24deg]"
            />
            <Stamp
                className="k-stamp5 top-[540px] left-[590px]"
                inkClassName="rotate-[-14deg] text-[38px]"
                style={{ animationDelay: '1.3s' }}
            >
                KEEPER
            </Stamp>
            <div className="k-bounce absolute top-[110px] left-[870px] z-2">
                <Mascot mood="cheer" size={330} />
            </div>
            <div className="k-boil absolute inset-0 z-3">
                <p
                    className="k-pop5 absolute top-[720px] left-[72px] w-[620px] font-type text-[19px]"
                    style={{ animationDelay: '2.4s' }}
                >
                    Happy with it? Keep it and the booth makes a QR code for your phone.
                </p>
                <div className="absolute top-[470px] left-[810px] z-3 flex w-[440px] flex-col items-start gap-3">
                    <TornLabel
                        tone="ink"
                        shape={REVIEW_ICONIC}
                        style={{ animationDelay: '1.6s' }}
                        className={`k-pop5 rotate-[-2deg] px-[22px] pt-[13px] pb-[9px] text-[44px] ${SPEECH}`}
                    >
                        Iconic.
                    </TornLabel>
                    <TornLabel
                        tone="ink"
                        shape={REVIEW_RULES}
                        style={{ animationDelay: '1.9s' }}
                        className={`k-pop5 rotate-[1deg] px-[13px] pt-2 pb-[5px] text-[26px] ${SPEECH}`}
                    >
                        Rules are meant to be broken, not you.
                    </TornLabel>
                </div>
                <Star
                    box={60}
                    scale={1}
                    color="#111111"
                    className="k-pop5 top-[100px] left-[1190px]"
                    style={{ animationDelay: '2.1s' }}
                />
                <Star
                    box={36}
                    scale={0.6}
                    color="#FF3C1F"
                    className="k-pop5 top-[400px] left-[830px]"
                    style={{ animationDelay: '2.2s' }}
                />
                <div className="absolute right-[48px] bottom-[120px] z-3 flex gap-4">
                    <TornLabel
                        as="button"
                        tone="paper"
                        shape={REVIEW_RETAKE}
                        className="k-pop5 rotate-[-0.7deg]"
                        style={{ animationDelay: '2.7s' }}
                        onClick={onRetake}
                    >
                        RETAKE
                    </TornLabel>
                    <TornLabel
                        as="button"
                        tone="ink"
                        shape={REVIEW_KEEP}
                        className="k-pop5 rotate-[-1.3deg]"
                        style={{ animationDelay: '2.85s' }}
                        onClick={onKeep}
                    >
                        KEEP IT →
                    </TornLabel>
                </div>
            </div>
            {failed && (
                <p role="alert" className="absolute right-[48px] bottom-[76px] z-3 font-type text-[19px]">
                    That one slipped. Try again.
                </p>
            )}
        </>
    );
}
