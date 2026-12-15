export type KioskState = 'idle' | 'preview' | 'challenge' | 'countdown' | 'review' | 'uploading' | 'share';

export type Mood = 'sleepy' | 'excited' | 'shocked' | 'focus' | 'cheer' | 'dizzy' | 'wink';

export interface KioskContext {
    state: KioskState;
    challengeIndex: number;
    photo: Blob | null;
    shareUrl: string | null;
    uploadFailed: boolean;
}

export type KioskEvent =
    | { type: 'START' }
    | { type: 'READY' }
    | { type: 'SHUFFLE'; index: number }
    | { type: 'GO' }
    | { type: 'CAPTURED'; photo: Blob }
    | { type: 'RETAKE' }
    | { type: 'KEEP' }
    | { type: 'UPLOADED'; shareUrl: string }
    | { type: 'UPLOAD_FAILED' }
    | { type: 'DONE' }
    | { type: 'TIMEOUT' };

export const initialContext: KioskContext = {
    state: 'idle',
    challengeIndex: 0,
    photo: null,
    shareUrl: null,
    uploadFailed: false,
};

export const MOOD_BY_STATE: Record<KioskState, Mood> = {
    idle: 'sleepy',
    preview: 'excited',
    challenge: 'shocked',
    countdown: 'focus',
    review: 'cheer',
    uploading: 'dizzy',
    share: 'wink',
};

// Countdown and uploading finish on their own, so a walk-away timeout never interrupts them.
const TIMEOUT_STATES: readonly KioskState[] = ['preview', 'challenge', 'review', 'share'];

// Events that don't apply to the current state return the same object, so double taps are harmless.
export function reducer(ctx: KioskContext, event: KioskEvent): KioskContext {
    switch (event.type) {
        case 'START':
            return ctx.state === 'idle' ? { ...initialContext, state: 'preview' } : ctx;
        case 'READY':
            return ctx.state === 'preview' ? { ...ctx, state: 'challenge' } : ctx;
        case 'SHUFFLE':
            return ctx.state === 'challenge' ? { ...ctx, challengeIndex: event.index } : ctx;
        case 'GO':
            return ctx.state === 'challenge' ? { ...ctx, state: 'countdown' } : ctx;
        case 'CAPTURED':
            return ctx.state === 'countdown'
                ? { ...ctx, state: 'review', photo: event.photo, uploadFailed: false }
                : ctx;
        case 'RETAKE':
            return ctx.state === 'review' ? { ...ctx, state: 'preview', photo: null, uploadFailed: false } : ctx;
        case 'KEEP':
            return ctx.state === 'review' ? { ...ctx, state: 'uploading', uploadFailed: false } : ctx;
        case 'UPLOADED':
            return ctx.state === 'uploading' ? { ...ctx, state: 'share', shareUrl: event.shareUrl } : ctx;
        case 'UPLOAD_FAILED':
            return ctx.state === 'uploading' ? { ...ctx, state: 'review', uploadFailed: true } : ctx;
        case 'DONE':
            return ctx.state === 'share' ? initialContext : ctx;
        case 'TIMEOUT':
            return TIMEOUT_STATES.includes(ctx.state) ? initialContext : ctx;
    }
}
