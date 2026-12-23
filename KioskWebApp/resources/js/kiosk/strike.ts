import { LAYOUT } from './content';
import { clamp, mix } from './draw';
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

export function finalSwing({ ball, width }: Strike, side: 1 | -1, u: number): [number, number, number, number] {
    const { pivot, radius, amplitude, ballWidth } = LAYOUT.pendulum;
    const q = 1 - Math.cos((Math.PI * u) / 2);
    // The pendulum can't reach every face on a wide screen, so the lean is capped and the pull covers the rest.
    const reach = Math.sin(amplitude);
    const end = Math.asin(clamp((ball[0] - pivot[0]) / radius, -reach, reach));
    const theta = mix(side * amplitude, end, q);
    const pull = q * q;
    return [
        pivot[0] + radius * Math.sin(theta) + pull * (ball[0] - pivot[0] - radius * Math.sin(end)),
        pivot[1] + radius * Math.cos(theta) + pull * (ball[1] - pivot[1] - radius * Math.cos(end)),
        mix(ballWidth, width, pull),
        (-theta * 180) / Math.PI,
    ];
}
