import { LAYOUT } from './content';
import { clamp } from './draw';
import type { Head } from './heads';

export interface Strike {
    scale: number;
    contact: [number, number];
    ball: [number, number];
    width: number;
}

// The hit was designed around faces this wide on the stage. Its size and offsets scale with the guest's face.
const DESIGNED_FACE = 180;
const SCALE = { min: 0.4, max: 2 };

export function strikeScale([, , , faceWidth]: Head) {
    return faceWidth === undefined ? 1 : clamp(faceWidth / DESIGNED_FACE, SCALE.min, SCALE.max);
}

export function strikeOn(head: Head, side: 1 | -1): Strike {
    const scale = strikeScale(head);
    const [x, crown] = head;
    const contact: [number, number] = [x + side * 72 * scale, crown + 90 * scale];
    return {
        scale,
        contact,
        ball: [contact[0] + side * 70 * scale, contact[1] - 21 * scale],
        width: LAYOUT.pendulum.impactWidth * scale,
    };
}
