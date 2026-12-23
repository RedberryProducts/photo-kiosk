import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import type { FaceBox, Head } from './heads';
import { holdHeads, HEADS, pickRandom, toStageHeads } from './heads';

const box = (x: number, width = 100, y = 300): FaceBox => ({ x, y, width, height: width });
const stage = { width: 1200, height: 800 };

describe('toStageHeads', () => {
    it('maps a centred face to the stage centre column', () => {
        expect(toStageHeads([box(550)], stage, false)).toEqual([[600, 275, 400, 100]]);
    });

    it('mirrors the live camera', () => {
        expect(toStageHeads([box(250)], stage, true)).toEqual([[900, 275, 400, 100]]);
    });

    it('uses the cover crop', () => {
        const wide = { width: 1600, height: 800 };
        expect(toStageHeads([box(100)], wide, false)).toEqual([]);
        expect(toStageHeads([box(750)], wide, false)).toEqual([[600, 275, 400, 100]]);
    });

    it('maps faces seen above the stage when the screen is taller than it', () => {
        const tall = { x: 0, y: -100, width: 1200, height: 1000 };
        const frame = { width: 1200, height: 1000 };
        expect(toStageHeads([box(550, 100, 400)], frame, false, tall)).toEqual([[600, 275, 400, 100]]);
        expect(toStageHeads([box(250, 100, 50)], frame, true, tall)).toEqual([[900, -75, 50, 100]]);
    });

    it('keeps a visible face near the top and aims at the stage edge', () => {
        expect(toStageHeads([{ x: 520, y: 20, width: 160, height: 160 }], stage, false)).toEqual([[600, 0, 180, 160]]);
    });

    it('measures the face in stage pixels, not camera pixels', () => {
        const small = { width: 600, height: 400 };
        expect(toStageHeads([box(250, 100, 100)], small, false)).toEqual([[600, 150, 400, 200]]);
    });

    it('ignores small background faces', () => {
        expect(toStageHeads([box(550, 40)], stage, false)).toEqual([]);
    });

    it('keeps the six widest, left to right', () => {
        const widths = [60, 70, 80, 90, 100, 110, 120, 130];
        const boxes = widths.map((width, i) => box(1000 - i * 130, width));
        const heads = toStageHeads(boxes, stage, false);
        expect(heads).toHaveLength(6);
        const xs = heads.map(([x]) => x);
        expect(xs).toEqual([...xs].sort((a, b) => a - b));
        expect(xs).not.toContain(1030);
        expect(xs).not.toContain(905);
    });
});

describe('pickRandom', () => {
    afterEach(() => {
        vi.restoreAllMocks();
    });

    it('gives every head in frame the same chance', () => {
        const heads: Head[] = [
            [100, 200],
            [400, 200],
            [700, 200],
            [1000, 200],
        ];
        const picks = [0, 0.24, 0.25, 0.49, 0.5, 0.74, 0.75, 0.99].map((roll) => {
            vi.spyOn(Math, 'random').mockReturnValue(roll);
            return pickRandom(heads)?.[0];
        });
        expect(picks).toEqual([100, 100, 400, 400, 700, 700, 1000, 1000]);
    });

    it('picks nobody from an empty frame', () => {
        expect(pickRandom([])).toBeNull();
    });
});

describe('holdHeads', () => {
    it('keeps a head missed for one sample', () => {
        const seen = holdHeads([], [[600, 200]], 0);
        expect(holdHeads(seen, [], 200).map(({ head }) => head)).toEqual([[600, 200]]);
    });

    it('forgets a head after the hold', () => {
        const seen = holdHeads([], [[600, 200]], 0);
        expect(holdHeads(seen, [], HEADS.holdMs + 1)).toEqual([]);
    });

    it('replaces a held head with its fresh position', () => {
        const seen = holdHeads([], [[600, 200]], 0);
        expect(holdHeads(seen, [[620, 210]], 200)).toEqual([{ head: [620, 210], at: 200 }]);
    });

    it('keeps heads left to right', () => {
        const seen = holdHeads([], [[900, 200]], 0);
        expect(holdHeads(seen, [[300, 200]], 200).map(({ head }) => head)).toEqual([
            [300, 200],
            [900, 200],
        ]);
    });
});
