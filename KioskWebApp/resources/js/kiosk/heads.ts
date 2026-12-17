import { STAGE } from './content';

export type Head = [number, number];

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

export function toStageHeads(boxes: FaceBox[], frame: { width: number; height: number }, mirrored: boolean): Head[] {
    const scale = Math.max(STAGE.width / frame.width, STAGE.height / frame.height);
    const cropX = (frame.width - STAGE.width / scale) / 2;
    const cropY = (frame.height - STAGE.height / scale) / 2;

    return boxes
        .map((box) => {
            const x = (box.x + box.width / 2 - cropX) * scale;
            const y = (box.y - box.height / 4 - cropY) * scale;
            return { head: [mirrored ? STAGE.width - x : x, y] as Head, width: box.width * scale };
        })
        .filter(
            ({ head: [x, y], width }) =>
                width >= HEADS.minWidth && x >= 0 && x <= STAGE.width && y >= 0 && y <= STAGE.height,
        )
        .sort((a, b) => b.width - a.width)
        .slice(0, HEADS.max)
        .map(({ head }) => head)
        .sort((a, b) => a[0] - b[0]);
}

export function pickRandom(heads: Head[]): Head | null {
    return heads.length ? heads[Math.floor(Math.random() * heads.length)] : null;
}

export function holdHeads(seen: SeenHead[], fresh: Head[], now: number): SeenHead[] {
    const near = (a: Head, b: Head) => Math.hypot(a[0] - b[0], a[1] - b[1]) <= HEADS.matchDistance;
    const held = seen.filter(({ head, at }) => now - at <= HEADS.holdMs && !fresh.some((f) => near(f, head)));
    return [...fresh.map((head) => ({ head, at: now })), ...held].sort((a, b) => a.head[0] - b.head[0]);
}
