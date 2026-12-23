import { describe, expect, it } from 'vite-plus/test';

import { keepInView } from './draw';

const stage = { x: 0, y: 0, width: 1200, height: 800 };
const wide = { x: -200, y: 0, width: 1600, height: 800 };

describe('keepInView', () => {
    it('leaves a label over a face near the middle where it is', () => {
        expect(keepInView(500, 400, 200, 0, stage)).toBe(500);
    });

    it('moves a label over a face at either side fully into view', () => {
        expect(keepInView(0, 400, 200, 0, stage)).toBe(224);
        expect(keepInView(1200, 400, 200, 0, stage)).toBe(976);
    });

    it('follows the face past the stage on a screen wider than it', () => {
        expect(keepInView(100, 400, 200, 0, wide)).toBe(100);
        expect(keepInView(-200, 400, 200, 0, wide)).toBe(24);
        expect(keepInView(1400, 400, 200, 0, wide)).toBe(1176);
    });

    it('makes room for the corners of a tilted label', () => {
        expect(keepInView(0, 400, 200, -90, stage)).toBeCloseTo(124);
        expect(keepInView(1200, 400, 200, 90, stage)).toBeCloseTo(1076);
    });
});
