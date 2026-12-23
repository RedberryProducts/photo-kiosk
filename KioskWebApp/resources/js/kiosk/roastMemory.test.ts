import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import { FALLBACKS } from './content';
import { AVOID_LIMIT, fallbackFor, roastLine } from './roast';
import { RoastMemory } from './roastMemory';

beforeEach(() => {
    const kept = new Map<string, string>();
    vi.stubGlobal('localStorage', {
        getItem: (key: string) => kept.get(key) ?? null,
        setItem: (key: string, value: string) => kept.set(key, value),
    });
});

afterEach(() => vi.unstubAllGlobals());

describe('RoastMemory', () => {
    it('shows a different fallback after each reload', () => {
        const shown = FALLBACKS.map(() => fallbackFor(new RoastMemory().nextTurn()));
        expect(new Set(shown).size).toBe(FALLBACKS.length);
    });

    it('remembers only the latest roasts, also after a reload', () => {
        const memory = new RoastMemory();
        for (let i = 0; i < AVOID_LIMIT + 2; i++) memory.remember({ ...FALLBACKS[0], setup: `Roast ${i}.` });
        const { recent } = new RoastMemory();
        expect(recent).toHaveLength(AVOID_LIMIT);
        expect(recent.at(-1)).toBe(roastLine({ ...FALLBACKS[0], setup: `Roast ${AVOID_LIMIT + 1}.` }));
    });
});
