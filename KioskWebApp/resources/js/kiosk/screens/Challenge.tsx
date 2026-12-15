import { splitInTwoLines } from '@/kiosk/challenges';
import { Mascot } from '@/kiosk/components/Mascot';
import {
    CHALLENGE_GO,
    CHALLENGE_HEADLINE,
    CHALLENGE_PROMPT,
    CHALLENGE_SHUFFLE,
    CHALLENGE_SPEECH,
    CHALLENGE_TAPES,
} from '@/kiosk/components/shapes';
import { Tape } from '@/kiosk/components/Tape';
import { SPEECH, TornLabel, TornLetters } from '@/kiosk/components/TornLabel';

interface Props {
    prompt: string;
    onShuffle: () => void;
    onGo: () => void;
}

export function Challenge({ prompt, onShuffle, onGo }: Props) {
    const [first, second] = splitInTwoLines(prompt);

    return (
        <>
            <div className="absolute top-[170px] right-0 left-0 z-3 flex flex-col items-center gap-[10px]">
                <TornLetters
                    words={CHALLENGE_HEADLINE}
                    label="CHALLENGE"
                    padding="2px 3px 1px"
                    className="rotate-[2deg] gap-x-[10px] gap-y-[4px]"
                />
                <TornLabel
                    tone="ink"
                    shape={CHALLENGE_PROMPT}
                    aria-live="polite"
                    className={`rotate-[-1.5deg] px-[38px] pt-[23px] pb-[15px] text-center text-[76px] ${SPEECH}`}
                >
                    {first}
                    {second && <br />}
                    {second}
                </TornLabel>
            </div>
            <Tape shape={CHALLENGE_TAPES[0]} className="top-[240px] left-[300px] h-[28px] w-[100px] rotate-[-40deg]" />
            <Tape shape={CHALLENGE_TAPES[1]} className="top-[236px] left-[900px] h-[28px] w-[100px] rotate-[36deg]" />
            <div className="absolute bottom-[16px] left-[30px] z-2">
                <Mascot mood="shocked" size={260} />
            </div>
            <div className="absolute bottom-[150px] left-[320px] z-3">
                <TornLabel
                    tone="ink"
                    shape={CHALLENGE_SPEECH}
                    className={`rotate-[1deg] px-[15px] pt-[9px] pb-[6px] text-[30px] ${SPEECH}`}
                >
                    You heard me. Jaw on the floor.
                </TornLabel>
            </div>
            <span className="absolute top-[760px] left-[800px] z-4 rotate-[-4deg] font-marker text-[24px] leading-[1.1]">
                no pressure. (some pressure)
            </span>
            <div className="absolute right-[48px] bottom-[130px] z-3 flex gap-4">
                <TornLabel
                    as="button"
                    tone="paper"
                    shape={CHALLENGE_SHUFFLE}
                    className="rotate-[-0.2deg]"
                    onClick={onShuffle}
                >
                    SHUFFLE ↻
                </TornLabel>
                <TornLabel as="button" tone="ink" shape={CHALLENGE_GO} className="rotate-[2.3deg]" onClick={onGo}>
                    GO →
                </TornLabel>
            </div>
        </>
    );
}
