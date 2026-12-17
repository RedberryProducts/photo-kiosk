import type { FaceBox } from './heads';

export const YUNET = { size: 640, strides: [8, 16, 32], threshold: 0.7, nmsIou: 0.3 } as const;

export type YuNetOutputs = Record<string, Float32Array>;

interface Scored extends FaceBox {
    score: number;
}

function iou(a: FaceBox, b: FaceBox) {
    const w = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x);
    const h = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y);
    if (w <= 0 || h <= 0) return 0;
    const overlap = w * h;
    return overlap / (a.width * a.height + b.width * b.height - overlap);
}

export function decodeYuNet(outputs: YuNetOutputs, threshold: number = YUNET.threshold): FaceBox[] {
    const found: Scored[] = [];
    for (const stride of YUNET.strides) {
        const cols = YUNET.size / stride;
        const cls = outputs[`cls_${stride}`];
        const obj = outputs[`obj_${stride}`];
        const bbox = outputs[`bbox_${stride}`];
        for (let i = 0; i < cls.length; i++) {
            const score = Math.sqrt(Math.min(Math.max(cls[i], 0), 1) * Math.min(Math.max(obj[i], 0), 1));
            if (score < threshold) continue;
            const [dx, dy, dw, dh] = bbox.subarray(i * 4, i * 4 + 4);
            const width = Math.exp(dw) * stride;
            const height = Math.exp(dh) * stride;
            const cx = ((i % cols) + dx) * stride;
            const cy = (Math.floor(i / cols) + dy) * stride;
            found.push({ x: cx - width / 2, y: cy - height / 2, width, height, score });
        }
    }

    const kept: Scored[] = [];
    for (const box of found.sort((a, b) => b.score - a.score)) {
        if (kept.every((other) => iou(box, other) <= YUNET.nmsIou)) kept.push(box);
    }
    return kept.map(({ x, y, width, height }) => ({ x, y, width, height }));
}

export function toYuNetInput(rgba: Uint8ClampedArray, width: number, height: number): Float32Array {
    const plane = YUNET.size * YUNET.size;
    const input = new Float32Array(3 * plane);
    for (let y = 0; y < height; y++) {
        for (let x = 0; x < width; x++) {
            const from = (y * width + x) * 4;
            const to = y * YUNET.size + x;
            input[to] = rgba[from + 2];
            input[plane + to] = rgba[from + 1];
            input[2 * plane + to] = rgba[from];
        }
    }
    return input;
}
