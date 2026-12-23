import { describe, expect, it } from 'vite-plus/test';

import { AVOID_LIMIT, CUES, roastText, seedFor, validPacket } from './roast';
import { TEST_ROAST } from './roast.fixture';

describe('seedFor', () => {
    it('asks for every theme once before repeating one', () => {
        for (const round of [0, 4, 8, 12]) {
            const themes = [0, 1, 2, 3].map((turn) => seedFor(round + turn, []).theme);
            expect(new Set(themes).size).toBe(4);
        }
    });

    it('sends only the theme, a cue from it and the roasts to avoid', () => {
        for (const turn of [0, 1, 2, 3]) {
            const seed = seedFor(turn, []);
            expect(Object.keys(seed)).toEqual(['theme', 'cue', 'avoid']);
            expect(CUES[seed.theme]).toContain(seed.cue);
        }
    });

    it('gives every theme both odd and even turns, so alternating shapes reach all of them', () => {
        const turns = [0, 1, 2, 3, 4, 5, 6, 7].map((turn) => `${seedFor(turn, []).theme} ${turn % 2}`);
        expect(new Set(turns).size).toBe(8);
    });

    it('sends only the latest roasts to avoid', () => {
        const recent = Array.from({ length: AVOID_LIMIT + 2 }, (_, i) => `Line ${i}.`);
        const seed = seedFor(0, recent);
        expect(seed.avoid).toEqual(recent.slice(-AVOID_LIMIT));
    });
});

describe('validPacket', () => {
    const good = TEST_ROAST;

    it('accepts a complete packet', () => {
        expect(validPacket(good)).toBe(true);
    });

    it('accepts the model’s text even when it breaks the copy rules', () => {
        expect(
            validPacket({ ...good, setup: 'Someone said they would never ever text again', item_a: 'One meeting.' }),
        ).toBe(true);
    });

    it.each([
        ['a missing field', { warranty: undefined }],
        ['an empty field', { beat: '' }],
        ['a blank field', { punchline: '   ' }],
        ['a field that is not text', { item_b: 3 }],
    ])('rejects the packet for %s', (_, change) => {
        expect(validPacket(JSON.parse(JSON.stringify({ ...good, ...change })))).toBe(false);
    });

    it('rejects non-objects', () => {
        expect(validPacket(null)).toBe(false);
        expect(validPacket([good])).toBe(false);
    });
});

describe('roastText', () => {
    it('joins the lines the guest saw, in their original casing', () => {
        expect(roastText(TEST_ROAST)).toBe('You said one thing.\nThen you did another.\nIn a test.');
    });
});
