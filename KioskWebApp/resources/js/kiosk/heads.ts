import { STAGE } from './content';
import type { View } from './stage';

export type Head = [x: number, crown: number, chin?: number, width?: number];

export interface FaceBox {
    x: number;
    y: number;
    width: number;
    height: number;
}

export const HEADS = { max: 6, minWidth: 50, matchDistance: 150, holdMs: 800 } as const;

export interface SeenHead {
    head: Head;
    at: number;
}

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value));

const FULL_STAGE: View = { x: 0, y: 0, width: STAGE.width, height: STAGE.height };

export function toStageHeads(
    boxes: FaceBox[],
    frame: { width: number; height: number },
    mirrored: boolean,
    area: View = FULL_STAGE,
): Head[] {
    const scale = Math.max(area.width / frame.width, area.height / frame.height);
    const cropX = (frame.width - area.width / scale) / 2;
    const cropY = (frame.height - area.height / scale) / 2;
    const right = area.x + area.width;
    const bottom = area.y + area.height;

    return boxes
        .map((box) => {
            const offset = (box.x + box.width / 2 - cropX) * scale;
            const centreY = area.y + (box.y + box.height / 2 - cropY) * scale;
            const crown = area.y + (box.y - box.height / 4 - cropY) * scale;
            const chin = area.y + (box.y + box.height - cropY) * scale;
            return { x: mirrored ? right - offset : area.x + offset, centreY, crown, chin, width: box.width * scale };
        })
        .filter(
            ({ x, centreY, width }) =>
                width >= HEADS.minWidth && x >= area.x && x <= right && centreY >= area.y && centreY <= bottom,
        )
        .map(({ x, crown, chin, width }) => ({ head: [x, clamp(crown, area.y, bottom), chin, width] as Head, width }))
        .sort((a, b) => b.width - a.width)
        .slice(0, HEADS.max)
        .map(({ head }) => head)
        .sort((a, b) => a[0] - b[0]);
}

export function pickRandom<T>(from: T[]): T | null {
    return from.length ? from[Math.floor(Math.random() * from.length)] : null;
}

export function holdHeads(seen: SeenHead[], fresh: Head[], now: number): SeenHead[] {
    const near = (a: Head, b: Head) => Math.hypot(a[0] - b[0], a[1] - b[1]) <= HEADS.matchDistance;
    const held = seen.filter(({ head, at }) => now - at <= HEADS.holdMs && !fresh.some((f) => near(f, head)));
    return [...fresh.map((head) => ({ head, at: now })), ...held].sort((a, b) => a.head[0] - b.head[0]);
}
