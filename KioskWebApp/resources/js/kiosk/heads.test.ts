import { describe, expect, it } from 'vite-plus/test';

import type { FaceBox, Head } from './heads';
import { holdHeads, HEADS, pickRandom, reaim, toStageHeads } from './heads';

const box = (x: number, width = 100, y = 300): FaceBox => ({ x, y, width, height: width });
const stage = { width: 1200, height: 800 };

describe('toStageHeads', () => {
    it('maps a centred face to the stage centre column', () => {
        expect(toStageHeads([box(550)], stage, false)).toEqual([[600, 275]]);
    });

    it('mirrors the live camera', () => {
        expect(toStageHeads([box(250)], stage, true)).toEqual([[900, 275]]);
    });

    it('uses the cover crop', () => {
        const wide = { width: 1600, height: 800 };
        expect(toStageHeads([box(100)], wide, false)).toEqual([]);
        expect(toStageHeads([box(750)], wide, false)).toEqual([[600, 275]]);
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

describe('reaim', () => {
    it('follows the nearest head', () => {
        const heads: Head[] = [
            [300, 200],
            [640, 230],
        ];
        expect(reaim([600, 200], heads, false)).toEqual({ aim: [640, 230], reassigned: false });
    });

    it('re-picks once when the guest left', () => {
        expect(reaim([600, 200], [[100, 200]], false)).toEqual({ aim: [100, 200], reassigned: true });
        expect(reaim([600, 200], [[100, 200]], true)).toEqual({ aim: null, reassigned: true });
    });

    it('picks someone who walked in after the start', () => {
        expect(reaim(null, [[620, 220]], false)).toEqual({ aim: [620, 220], reassigned: true });
    });

    it('stays a group hit when nobody walked in', () => {
        expect(reaim(null, [], false)).toEqual({ aim: null, reassigned: false });
    });

    it('turns into a group hit when nobody is left', () => {
        expect(reaim([600, 200], [], false).aim).toBeNull();
    });
});

describe('pickRandom', () => {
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
