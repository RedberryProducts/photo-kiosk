import { describe, expect, it } from 'vite-plus/test';

import type { Head } from './heads';
import { strikeOn, strikeScale } from './strike';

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
