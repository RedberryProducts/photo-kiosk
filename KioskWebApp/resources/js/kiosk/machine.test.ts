import { describe, expect, it } from 'vite-plus/test';

import { CHALLENGES, nextChallengeIndex, splitInTwoLines } from './challenges';
import { initialContext, MOOD_BY_STATE, reducer, type KioskContext, type KioskEvent, type KioskState } from './machine';

const STATES: KioskState[] = ['idle', 'preview', 'challenge', 'countdown', 'review', 'uploading', 'share'];

const photo = new Blob(['photo'], { type: 'image/jpeg' });

const EVENTS: KioskEvent[] = [
    { type: 'START' },
    { type: 'READY' },
    { type: 'SHUFFLE', index: 4 },
    { type: 'GO' },
    { type: 'CAPTURED', photo },
    { type: 'RETAKE' },
    { type: 'KEEP' },
    { type: 'UPLOADED', shareUrl: 'https://example.invalid/p/X' },
    { type: 'UPLOAD_FAILED' },
    { type: 'DONE' },
    { type: 'TIMEOUT' },
];

function event(type: KioskEvent['type']): KioskEvent {
    return EVENTS.find((e) => e.type === type)!;
}

// Non-default values everywhere, so resets and kept fields are visible.
function at(state: KioskState): KioskContext {
    return { state, challengeIndex: 2, photo, shareUrl: 'https://example.invalid/p/OLD', uploadFailed: true };
}

const TRANSITIONS: [KioskState, KioskEvent['type'], KioskContext][] = [
    ['idle', 'START', { ...initialContext, state: 'preview' }],
    ['preview', 'READY', { ...at('preview'), state: 'challenge' }],
    ['challenge', 'SHUFFLE', { ...at('challenge'), challengeIndex: 4 }],
    ['challenge', 'GO', { ...at('challenge'), state: 'countdown' }],
    ['countdown', 'CAPTURED', { ...at('countdown'), state: 'review', photo, uploadFailed: false }],
    ['review', 'RETAKE', { ...at('review'), state: 'preview', photo: null, uploadFailed: false }],
    ['review', 'KEEP', { ...at('review'), state: 'uploading', uploadFailed: false }],
    ['uploading', 'UPLOADED', { ...at('uploading'), state: 'share', shareUrl: 'https://example.invalid/p/X' }],
    ['uploading', 'UPLOAD_FAILED', { ...at('uploading'), state: 'review', uploadFailed: true }],
    ['share', 'DONE', initialContext],
    ['preview', 'TIMEOUT', initialContext],
    ['challenge', 'TIMEOUT', initialContext],
    ['review', 'TIMEOUT', initialContext],
    ['share', 'TIMEOUT', initialContext],
];

describe('reducer', () => {
    it.each(TRANSITIONS)('%s + %s', (from, type, expected) => {
        expect(reducer(at(from), event(type))).toEqual(expected);
    });

    const ignored = STATES.flatMap((state) =>
        EVENTS.filter((e) => !TRANSITIONS.some(([from, type]) => from === state && type === e.type)).map(
            (e): [KioskState, KioskEvent['type']] => [state, e.type],
        ),
    );

    it.each(ignored)('ignores %s + %s and returns the same context', (state, type) => {
        const ctx = at(state);

        expect(reducer(ctx, event(type))).toBe(ctx);
    });

    it('keeps the photo when the upload fails', () => {
        const next = reducer({ ...initialContext, state: 'uploading', photo }, { type: 'UPLOAD_FAILED' });

        expect(next.photo).toBe(photo);
        expect(next.uploadFailed).toBe(true);
    });

    it('ignores TIMEOUT during countdown and uploading', () => {
        for (const state of ['countdown', 'uploading'] as const) {
            const ctx = at(state);
            expect(reducer(ctx, { type: 'TIMEOUT' })).toBe(ctx);
        }
    });
});

describe('MOOD_BY_STATE', () => {
    it('has a mood for every state', () => {
        expect(Object.keys(MOOD_BY_STATE).sort()).toEqual([...STATES].sort());
    });
});

describe('challenges', () => {
    it('has ten prompts, starting with the design one', () => {
        expect(CHALLENGES).toHaveLength(10);
        expect(CHALLENGES[0]).toBe('SHOW ME YOUR BEST SHOCKED FACE!');
    });

    it('never repeats the current prompt', () => {
        let seed = 42;
        const random = () => {
            seed = (seed * 1664525 + 1013904223) % 4294967296;
            return seed / 4294967296;
        };

        let current = 0;
        for (let i = 0; i < 200; i++) {
            const next = nextChallengeIndex(current, CHALLENGES.length, random);
            expect(next).not.toBe(current);
            expect(next).toBeGreaterThanOrEqual(0);
            expect(next).toBeLessThan(CHALLENGES.length);
            current = next;
        }
    });

    it('returns 0 when there is only one prompt', () => {
        expect(nextChallengeIndex(0, 1, () => 0.7)).toBe(0);
    });

    it('splits a prompt into two lines as the design does', () => {
        expect(splitInTwoLines('SHOW ME YOUR BEST SHOCKED FACE!')).toEqual(['SHOW ME YOUR BEST', 'SHOCKED FACE!']);
        expect(splitInTwoLines('GO!')).toEqual(['GO!']);
    });
});
