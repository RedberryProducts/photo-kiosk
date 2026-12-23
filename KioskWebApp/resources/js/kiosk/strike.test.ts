import { describe, expect, it } from 'vite-plus/test';

import type { Head } from './heads';
import { finalSwing, strikeOn, strikeScale } from './strike';

const face = (width: number): Head => [600, 200, 200 + width * 1.5, width];

describe('strikeScale', () => {
    it('keeps the designed size when the face width is unknown', () => {
        expect(strikeScale([600, 200])).toBe(1);
    });

    it('follows the face width', () => {
        expect(strikeScale(face(180))).toBe(1);
        expect(strikeScale(face(90))).toBe(0.5);
        expect(strikeScale(face(270))).toBe(1.5);
    });

    it('stays within limits for very far and very near faces', () => {
        expect(strikeScale(face(50))).toBe(0.4);
        expect(strikeScale(face(700))).toBe(2);
    });
});

describe('strikeOn', () => {
    it('keeps the designed hit when the face width is unknown', () => {
        expect(strikeOn([600, 200], 1)).toEqual({ scale: 1, contact: [672, 290], ball: [742, 269], width: 216 });
    });

    it('lands a smaller ball closer to a far face', () => {
        expect(strikeOn(face(90), 1)).toEqual({ scale: 0.5, contact: [636, 245], ball: [671, 234.5], width: 108 });
    });

    it('mirrors the hit from the other side', () => {
        expect(strikeOn(face(90), -1)).toMatchObject({ contact: [564, 245], ball: [529, 234.5] });
    });
});

describe('finalSwing', () => {
    const edges: Head[] = [
        [1500, 200, 500, 360],
        [1200, 200, 500, 360],
        [600, 200, 350, 90],
        [0, 200, 500, 360],
        [-300, 200, 500, 360],
    ];

    it('ends exactly on the strike, even at the edges of a wide screen', () => {
        for (const head of edges) {
            for (const side of [1, -1] as const) {
                const strike = strikeOn(head, side);
                const [x, y, width] = finalSwing(strike, side, 1);
                expect(x).toBeCloseTo(strike.ball[0]);
                expect(y).toBeCloseTo(strike.ball[1]);
                expect(width).toBeCloseTo(strike.width);
            }
        }
    });

    it('never leans the chain further than the designed swing', () => {
        for (const head of edges) {
            for (const side of [1, -1] as const) {
                for (const u of [0, 0.25, 0.5, 0.75, 1]) {
                    expect(Math.abs(finalSwing(strikeOn(head, side), side, u)[3])).toBeLessThan(41);
                }
            }
        }
    });
});
