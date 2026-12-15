import { useCallback, useEffect, useReducer, useState, type ReactNode } from 'react';

import { CHALLENGES, nextChallengeIndex } from '@/kiosk/challenges';
import { CameraPlate } from '@/kiosk/components/CameraPlate';
import { CameraView } from '@/kiosk/components/CameraView';
import { ErrorBoundary } from '@/kiosk/components/ErrorBoundary';
import {
    BOOTH_TAG,
    PLATE_CHALLENGE,
    PLATE_COUNTDOWN,
    PLATE_PREVIEW,
    TEAR_BOTTOM,
    TEAR_RIP,
    TEAR_TOP,
} from '@/kiosk/components/shapes';
import { Stage } from '@/kiosk/components/Stage';
import { HALFTONE, Texture } from '@/kiosk/components/Texture';
import { TornLabel } from '@/kiosk/components/TornLabel';
import { initialContext, reducer, type KioskState } from '@/kiosk/machine';
import { Challenge } from '@/kiosk/screens/Challenge';
import { CaptureSmash, Countdown } from '@/kiosk/screens/Countdown';
import { Idle } from '@/kiosk/screens/Idle';
import { Preview } from '@/kiosk/screens/Preview';
import { Review } from '@/kiosk/screens/Review';
import { Share } from '@/kiosk/screens/Share';
import { Uploading } from '@/kiosk/screens/Uploading';
import { uploadPhoto } from '@/kiosk/upload';
import { useCamera } from '@/kiosk/useCamera';
import { useIdleReset } from '@/kiosk/useIdleReset';

interface Party {
    tagline: string;
    photoCaption: string;
}

// Each design screen has its own grain seed.
const GRAIN_SEED: Record<KioskState, number> = {
    idle: 27,
    preview: 96,
    challenge: 67,
    countdown: 55,
    review: 19,
    uploading: 57,
    share: 57,
};

const PLATE_SHAPE: Partial<Record<KioskState, string>> = {
    preview: PLATE_PREVIEW,
    challenge: PLATE_CHALLENGE,
    countdown: PLATE_COUNTDOWN,
};

const IDLE_STATES: readonly KioskState[] = ['preview', 'challenge', 'review'];
const IDLE_MS = 45_000;
const SHARE_SECONDS = 60;
// The tear's paper and *RRRIP* are gone by 760 ms; taps are blocked until then (the cap is 1200 ms).
const TEAR_MS = 800;
// The capture flash, crack and SMASH! last the final second of Motion4's 4 s loop.
const SMASH_MS = 1000;

const boothTag = (
    <TornLabel
        tone="ink"
        shape={BOOTH_TAG}
        className="pointer-events-none absolute top-[22px] left-[30px] z-5 rotate-[-2deg] px-3 pt-[6px] pb-[3px] font-display text-[16px] tracking-[0.04em]"
    >
        REDBERRY · BIG BREAK BOOTH
    </TornLabel>
);

function Frame({ state, children }: { state: KioskState; children: ReactNode }) {
    return (
        <Stage>
            <div
                className="absolute inset-0 bg-tape font-sans leading-[normal] text-ink select-none [-webkit-touch-callout:none]"
                onContextMenu={(event) => event.preventDefault()}
            >
                <Texture seed={GRAIN_SEED[state]} />
                {boothTag}
                {children}
            </div>
        </Stage>
    );
}

// Motion2Tear: the idle screen rips in two over the fresh preview. The full-stage box swallows taps meanwhile.
function Tear({ tagline }: { tagline: string }) {
    return (
        <div aria-hidden="true" className="k-motion-only absolute inset-0 z-4">
            {[
                { motion: 'k-tear-top', shape: TEAR_TOP, filter: 'drop-shadow(0 6px 0 #FFFFFF)' },
                { motion: 'k-tear-bottom', shape: TEAR_BOTTOM, filter: undefined },
            ].map(({ motion, shape, filter }) => (
                <div key={motion} className={`${motion} absolute inset-0`} style={{ clipPath: shape, filter }}>
                    <div inert className="k-still absolute inset-0 bg-tape shadow-[inset_0_0_140px_rgba(60,40,0,0.35)]">
                        <div className="absolute right-0 bottom-0 h-[420px] w-[520px]" style={HALFTONE} />
                        {boothTag}
                        <Idle tagline={tagline} onStart={() => {}} />
                    </div>
                </div>
            ))}
            <div className="k-rip absolute top-[440px] left-[470px] z-5">
                <span className="bg-paper px-[22px] py-[6px] font-marker text-[72px]" style={{ clipPath: TEAR_RIP }}>
                    *RRRIP*
                </span>
            </div>
        </div>
    );
}

// A flag that switches itself off after `ms`, for overlays that outlive the state that started them.
function usePulse(ms: number): [boolean, () => void] {
    const [on, setOn] = useState(false);

    useEffect(() => {
        if (!on) {
            return;
        }

        const timer = setTimeout(() => setOn(false), ms);

        return () => clearTimeout(timer);
    }, [on, ms]);

    return [on, useCallback(() => setOn(true), [])];
}

function useObjectUrl(blob: Blob | null): string | null {
    const [url, setUrl] = useState<string | null>(null);

    useEffect(() => {
        if (!blob) {
            return;
        }

        const created = URL.createObjectURL(blob);
        setUrl(created);

        return () => {
            URL.revokeObjectURL(created);
            setUrl(null);
        };
    }, [blob]);

    return url;
}

function Flow({ party }: { party: Party }) {
    const [ctx, dispatch] = useReducer(reducer, initialContext);
    const { state } = ctx;
    const plateShape = PLATE_SHAPE[state];
    const camera = useCamera(plateShape !== undefined);
    const { capture } = camera;
    const photoUrl = useObjectUrl(ctx.photo);
    const [count, setCount] = useState<3 | 2 | 1>(3);
    const [progress, setProgress] = useState(0);
    const [secondsLeft, setSecondsLeft] = useState(SHARE_SECONDS);
    const [tearing, tear] = usePulse(TEAR_MS);
    const [smashing, smash] = usePulse(SMASH_MS);

    const timeout = useCallback(() => dispatch({ type: 'TIMEOUT' }), []);
    useIdleReset(IDLE_STATES.includes(state), IDLE_MS, timeout);

    useEffect(() => {
        if (state !== 'countdown') {
            return;
        }

        let current = true;
        const timers = [
            setTimeout(() => setCount(2), 1000),
            setTimeout(() => setCount(1), 2000),
            setTimeout(() => {
                smash();
                void capture().then((photo) => {
                    if (current) {
                        dispatch({ type: 'CAPTURED', photo });
                    }
                });
            }, 3000),
        ];

        return () => {
            current = false;
            timers.forEach(clearTimeout);
            setCount(3);
        };
    }, [state, capture, smash]);

    useEffect(() => {
        if (state !== 'uploading' || !ctx.photo) {
            return;
        }

        // A result that lands after we left `uploading` must not move the flow.
        let current = true;
        uploadPhoto(ctx.photo, (fraction) => current && setProgress(fraction)).then(
            ({ shareUrl }) => current && dispatch({ type: 'UPLOADED', shareUrl }),
            () => current && dispatch({ type: 'UPLOAD_FAILED' }),
        );

        return () => {
            current = false;
            setProgress(0);
        };
    }, [state, ctx.photo]);

    useEffect(() => {
        if (state !== 'share') {
            return;
        }

        let left = SHARE_SECONDS;
        const timer = setInterval(() => {
            left -= 1;
            setSecondsLeft(left);

            if (left <= 0) {
                dispatch({ type: 'TIMEOUT' });
            }
        }, 1000);

        return () => {
            clearInterval(timer);
            setSecondsLeft(SHARE_SECONDS);
        };
    }, [state]);

    return (
        <Frame state={state}>
            {/* Rendered outside the screen switch so the <video> survives preview → challenge → countdown. */}
            {plateShape && (
                <CameraPlate shape={plateShape}>
                    <CameraView videoRef={camera.videoRef} status={camera.status} />
                </CameraPlate>
            )}
            {state === 'idle' && (
                <Idle
                    tagline={party.tagline}
                    onStart={() => {
                        dispatch({ type: 'START' });
                        tear();
                    }}
                />
            )}
            {state === 'preview' && <Preview onReady={() => dispatch({ type: 'READY' })} />}
            {state === 'challenge' && (
                <Challenge
                    prompt={CHALLENGES[ctx.challengeIndex]}
                    onShuffle={() =>
                        dispatch({ type: 'SHUFFLE', index: nextChallengeIndex(ctx.challengeIndex, CHALLENGES.length) })
                    }
                    onGo={() => dispatch({ type: 'GO' })}
                />
            )}
            {state === 'countdown' && <Countdown count={count} />}
            {state === 'review' && (
                <Review
                    photoUrl={photoUrl}
                    caption={party.photoCaption}
                    failed={ctx.uploadFailed}
                    onRetake={() => dispatch({ type: 'RETAKE' })}
                    onKeep={() => dispatch({ type: 'KEEP' })}
                />
            )}
            {state === 'uploading' && <Uploading progress={progress} />}
            {state === 'share' && <Share secondsLeft={secondsLeft} onDone={() => dispatch({ type: 'DONE' })} />}
            {tearing && <Tear tagline={party.tagline} />}
            {smashing && <CaptureSmash />}
        </Frame>
    );
}

export default function Kiosk({ party }: { party: Party }) {
    return (
        <ErrorBoundary
            fallback={(reset) => (
                <Frame state="idle">
                    <Idle tagline={party.tagline} onStart={reset} />
                </Frame>
            )}
        >
            <Flow party={party} />
        </ErrorBoundary>
    );
}
