import { describe, expect, it } from 'vite-plus/test';

import { chainLinks, underFace } from './draw';

const stage = { x: 0, y: 0, width: 1200, height: 800 };
const wide = { x: -200, y: 0, width: 1600, height: 800 };
const tall = { x: 0, y: -200, width: 1200, height: 1200 };

describe('underFace', () => {
    it('puts the label just under the chin, high or low in the frame', () => {
        expect(underFace([500, 0, 150], 400, 200, 0, stage)).toEqual([500, 274]);
        expect(underFace([500, 200, 450], 400, 200, 0, stage)).toEqual([500, 574]);
    });

    it('keeps the label in view under a face at either side', () => {
        expect(underFace([0, 0, 150], 400, 200, 0, stage)).toEqual([224, 274]);
        expect(underFace([1200, 0, 150], 400, 200, 0, stage)).toEqual([976, 274]);
    });

    it('keeps the label in view under a face near the bottom', () => {
        expect(underFace([500, 500, 750], 400, 200, 0, stage)).toEqual([500, 676]);
    });

    it('uses the whole visible area on a screen shaped unlike the stage', () => {
        expect(underFace([-200, 0, 150], 400, 200, 0, wide)).toEqual([24, 274]);
        expect(underFace([1400, 0, 150], 400, 200, 0, wide)).toEqual([1176, 274]);
        expect(underFace([500, 500, 750], 400, 200, 0, tall)).toEqual([500, 874]);
    });

    it('makes room for the corners of a tilted label', () => {
        const [x, y] = underFace([0, 0, 150], 400, 200, -90, stage);
        expect(x).toBeCloseTo(124);
        expect(y).toBeCloseTo(374);
    });

    it('uses the designed height when the chin is unknown', () => {
        expect(underFace([500, 200], 400, 200, 0, stage)).toEqual([500, 605]);
    });
});

describe('chainLinks', () => {
    it('keeps the designed chain when it already reaches the top', () => {
        expect(chainLinks(216, 269, 0)).toBe(9);
    });

    it('adds links so a small ball still hangs from the top of the screen', () => {
        const width = 86.4;
        const links = chainLinks(width, 500, 0);
        const top = (985 + links * 92) * (width / 800);
        expect(top).toBeGreaterThanOrEqual(500);
    });

    it('needs more links when the chain leans', () => {
        expect(chainLinks(86.4, 500, 40)).toBeGreaterThan(chainLinks(86.4, 500, 0));
    });

    it('stays short enough to draw when the chain lies flat', () => {
        expect(chainLinks(86.4, 800, 90)).toBeLessThan(500);
        expect(chainLinks(86.4, 800, -90)).toBeLessThan(500);
    });

    it('stays short enough to draw when the screen has no width', () => {
        expect(chainLinks(86.4, Infinity, 0)).toBeLessThan(500);
    });

    it('still reaches the top of a portrait screen', () => {
        const width = 86.4;
        const top = (985 + chainLinks(width, 2100, 40) * 92) * (width / 800) * Math.cos((40 * Math.PI) / 180);
        expect(top).toBeGreaterThanOrEqual(2100);
    });
});
