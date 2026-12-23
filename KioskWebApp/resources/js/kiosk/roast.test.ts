import { describe, expect, it } from 'vite-plus/test';

import { FALLBACKS } from './content';
import { validRoast } from './draw';
import { AVOID_LIMIT, fallbackFor, roastText, SCENES, seedFor, toPacket, validPacket } from './roast';

describe('seedFor', () => {
    it('asks for every theme once before repeating one', () => {
        for (const round of [0, 4, 8, 12]) {
            const themes = [0, 1, 2, 3].map((turn) => seedFor(round + turn, []).theme);
            expect(new Set(themes).size).toBe(4);
        }
    });

    it('picks a scene from the theme', () => {
        for (const turn of [0, 1, 2, 3]) {
            const { theme, scene } = seedFor(turn, []);
            expect(SCENES[theme]).toContain(scene);
        }
    });

    it('alternates the shapes, and gives every theme both', () => {
        const seeds = [0, 1, 2, 3, 4, 5, 6, 7].map((turn) => seedFor(turn, []));
        seeds.forEach(({ shape }, turn) => expect(shape).toBe(turn % 2 === 0 ? 'story' : 'diagnosis'));
        expect(new Set(seeds.map(({ theme, shape }) => `${theme} ${shape}`)).size).toBe(8);
    });

    it('sends no camera detail and only the latest lines to avoid', () => {
        const recent = Array.from({ length: AVOID_LIMIT + 2 }, (_, i) => `Line ${i}.`);
        const seed = seedFor(0, recent);
        expect(seed.avoid).toEqual(recent.slice(-AVOID_LIMIT));
    });
});

describe('fallbackFor', () => {
    it('reserves a roast from the theme the model was asked for', () => {
        expect(seedFor(0, []).theme).toBe('WORK_BREAKDOWN');
        expect(fallbackFor(0).setup).toBe('You booked a meeting.');
        expect(seedFor(1, []).theme).toBe('BREAK_UP');
        expect(fallbackFor(1).setup).toBe('You deleted your ex’s number.');
    });
});

describe('validPacket', () => {
    const good = FALLBACKS[0];

    it('accepts every prewritten fallback', () => {
        for (const packet of FALLBACKS) expect(validPacket(packet)).toBe(true);
    });

    it('keeps every prewritten fallback within the booth copy rules', () => {
        for (const packet of FALLBACKS) expect(validRoast(packet), packet.setup).toBe(true);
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

describe('toPacket', () => {
    const flat = {
        setup: 'You said it was done.',
        beat: 'You opened the file.',
        punchline: 'Then you renamed it final.',
        item_a: 'late draft',
        item_b: 'fresh excuse',
        condition: 'Now the deadline has your draft and your excuse.',
        repair: 'Print the first page and point at it like the rest is loading.',
        warranty: 'Void if someone asks for page two.',
        bright_side: 'You stay calm when everyone else starts counting minutes.',
    };
    const { item_a, item_b, condition, ...rest } = flat;
    const nested = { roast: { ...rest, situation: { item_a, item_b, condition } } };

    it('keeps a flat packet as it is', () => {
        expect(toPacket(flat)).toEqual(flat);
    });

    it('flattens the wrapped packet with a nested situation', () => {
        expect(toPacket(nested)).toEqual(flat);
    });

    it('rejects a nested packet that misses a situation field', () => {
        expect(toPacket({ roast: { ...rest, situation: { item_a, item_b } } })).toBeNull();
    });

    it('rejects anything that is not a packet', () => {
        expect(toPacket(null)).toBeNull();
        expect(toPacket({ roast: 'no' })).toBeNull();
        expect(toPacket([flat])).toBeNull();
    });
});

describe('roastText', () => {
    it('joins the lines the guest saw, in their original casing', () => {
        expect(roastText(FALLBACKS[0])).toBe('You booked a meeting.\nAbout having fewer meetings.\nEvery Monday.');
    });
});
