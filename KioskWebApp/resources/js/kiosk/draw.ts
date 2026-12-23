import QRCode from 'qrcode';

import type { RoastPacket } from './content';
import { LAYOUT, TIMING } from './content';
import type { Head } from './heads';
import type { View } from './stage';
import { view } from './stage';

type Ctx = CanvasRenderingContext2D;

export const YELLOW = '#F8E655';
export const clamp = (n: number, a = 0, b = 1) => Math.max(a, Math.min(b, n));
export const smooth = (n: number) => (1 - Math.cos(Math.PI * clamp(n))) / 2;
export const mix = (a: number, b: number, t: number) => a + (b - a) * t;
const rad = (deg: number) => (deg * Math.PI) / 180;

export function art(ctx: Ctx, img: HTMLImageElement, x: number, y: number, w: number, h = 0, deg = 0, alpha = 1) {
    h = h || (w * img.naturalHeight) / img.naturalWidth;
    ctx.save();
    ctx.globalAlpha = alpha;
    ctx.translate(x, y);
    ctx.rotate(rad(deg));
    ctx.drawImage(img, -w / 2, -h / 2, w, h);
    ctx.restore();
}

const STRIP = { size: 107.14, pad: 22, height: 109, baseline: 92, deep: 125, deepBaseline: 88 };

function stripBox(ctx: Ctx, text: string) {
    const deep = text.includes(',');
    ctx.font = `${STRIP.size}px Soulcraft`;
    return {
        text: text.toUpperCase(),
        width: ctx.measureText(text.toUpperCase()).width + 2 * STRIP.pad,
        height: deep ? STRIP.deep : STRIP.height,
        baseline: deep ? STRIP.deepBaseline : STRIP.baseline,
    };
}

export function strip(ctx: Ctx, text: string, x: number, y: number, scale: number, deg = 0, alpha = 1) {
    ctx.save();
    const box = stripBox(ctx, text);
    ctx.globalAlpha = alpha;
    ctx.translate(x, y);
    ctx.rotate(rad(deg));
    ctx.scale(scale, scale);
    ctx.translate(-box.width / 2, -box.height / 2);
    ctx.fillStyle = YELLOW;
    ctx.fillRect(0, 0, box.width, box.height);
    ctx.fillStyle = '#000';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'alphabetic';
    ctx.fillText(box.text, STRIP.pad, box.baseline);
    ctx.restore();
}

export function stripSize(ctx: Ctx, text: string) {
    ctx.save();
    const { width, height } = stripBox(ctx, text);
    ctx.restore();
    return { width, height };
}

const EDGE = 24;
const LABEL_Y = 605;

export function underFace([x, , chin]: Head, width: number, height: number, deg: number, area: View): [number, number] {
    const a = Math.abs(rad(deg));
    const reachX = (width * Math.cos(a) + height * Math.sin(a)) / 2 + EDGE;
    const reachY = (height * Math.cos(a) + width * Math.sin(a)) / 2 + EDGE;
    const y = chin === undefined ? LABEL_Y : chin + reachY;
    return [clamp(x, area.x + reachX, area.x + area.width - reachX), Math.min(y, area.y + area.height - reachY)];
}

export function tape(ctx: Ctx, text: string, x: number, y: number, height: number, deg: number, maxWidth = 1086) {
    const size = stripSize(ctx, text);
    strip(ctx, text, x, y, Math.min(height / size.height, maxWidth / size.width), deg);
}

const CAPTION = { size: 26, pad: 24, height: 58, baseline: 38 };

export function line(ctx: Ctx, text: string, x: number, baseline: number, scale: number) {
    ctx.save();
    ctx.font = `700 ${CAPTION.size}px Sora`;
    const width = ctx.measureText(text).width + 2 * CAPTION.pad;
    ctx.translate(x, baseline);
    ctx.scale(scale, scale);
    ctx.fillStyle = '#000';
    ctx.fillRect(-width / 2, -CAPTION.baseline, width, CAPTION.height);
    ctx.fillStyle = YELLOW;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'alphabetic';
    ctx.fillText(text, 0, 0);
    ctx.restore();
}

export function button(ctx: Ctx, text: string, x: number, y: number, width: number) {
    ctx.save();
    ctx.font = `700 ${CAPTION.size}px Sora`;
    const w = ctx.measureText(text).width + 2 * CAPTION.pad;
    const scale = width / w;
    ctx.translate(x, y);
    ctx.scale(scale, scale);
    ctx.translate(-w / 2, -CAPTION.height / 2);
    ctx.fillStyle = '#000';
    ctx.fillRect(1, 1, w - 2, CAPTION.height - 2);
    ctx.strokeStyle = YELLOW;
    ctx.lineWidth = 2;
    ctx.strokeRect(1, 1, w - 2, CAPTION.height - 2);
    ctx.fillStyle = YELLOW;
    ctx.textAlign = 'left';
    ctx.textBaseline = 'alphabetic';
    ctx.fillText(text, CAPTION.pad, CAPTION.baseline);
    ctx.restore();
}

const HEADLINE_SIZE = 131.43;
const HEADLINE_ROWS: Record<'idle' | 'printing' | 'pickup', [number, number, number, number][]> = {
    idle: [
        [30, 113, -1, 1127.5],
        [181, 242, 1, 828.3],
    ],
    printing: [
        [232.5, 113, -1, 728.6],
        [50, 242, 1, 1087.3],
    ],
    pickup: [
        [290, 113, -1, 620],
        [135, 242, 1, 930],
    ],
};

export function headline(
    ctx: Ctx,
    name: keyof typeof HEADLINE_ROWS,
    lines: readonly string[],
    x: number,
    y: number,
    w: number,
    h: number,
) {
    ctx.save();
    ctx.translate(x - w / 2, y - h / 2);
    ctx.scale(w / 1200, h / 283);
    ctx.font = `${HEADLINE_SIZE}px "Soulcraft Tight"`;
    ctx.fillStyle = YELLOW;
    ctx.textAlign = 'left';
    ctx.textBaseline = 'alphabetic';
    HEADLINE_ROWS[name].forEach(([left, baseline, deg, width], i) => {
        const text = lines[i] ?? '';
        ctx.save();
        ctx.translate(left, baseline);
        ctx.rotate(rad(deg));
        ctx.save();
        ctx.scale(width / ctx.measureText(text).width, 1);
        ctx.fillText(text, 0, 0);
        ctx.restore();
        ctx.fillStyle = 'rgba(0,0,0,.78)';
        for (const [sx, sy, sw, sh] of specks(`${name}${i}`, width)) ctx.fillRect(sx, sy, sw, sh);
        ctx.fillStyle = YELLOW;
        ctx.restore();
    });
    ctx.restore();
}

const speckCache = new Map<string, [number, number, number, number][]>();

function specks(key: string, width: number) {
    let list = speckCache.get(key);
    if (list) return list;
    let seed = Array.from(key).reduce((h, c) => (h * 31 + c.charCodeAt(0)) >>> 0, 2166136261);
    const random = () => {
        seed = (seed * 1664525 + 1013904223) >>> 0;
        return seed / 2 ** 32;
    };
    list = Array.from({ length: Math.round(width * 115 * 0.016) }, () => [
        Math.floor(random() * width),
        -108 + Math.floor(random() * 115),
        1 + Math.floor(random() * 3),
        1 + Math.floor(random() * 3),
    ]);
    speckCache.set(key, list);
    return list;
}

export function logo(ctx: Ctx, img: HTMLImageElement) {
    const [x, y, w, h] = LAYOUT.logo;
    ctx.drawImage(img, x, y, w, h);
}

const CHAIN = { start: 985, step: 92, links: 9, most: 400, flattest: 0.25 };

export function chainLinks(w: number, reach: number, deg: number) {
    // A chain lying flat never reaches the top, so the lean stops counting before the links run away.
    const length = (reach / Math.max(Math.cos(rad(deg)), CHAIN.flattest) / w) * 800;
    return clamp(Math.ceil((length - CHAIN.start) / CHAIN.step), CHAIN.links, CHAIN.most);
}

export function ball(
    ctx: Ctx,
    img: HTMLImageElement,
    x: number,
    y: number,
    w: number,
    deg: number,
    reach = y - view.y,
) {
    const links = chainLinks(w, reach, deg);
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rad(deg));
    const unit = w / 800;
    for (let j = 1; j <= links; j++) {
        const broad = j % 2 === 0;
        for (const [color, thickness] of [
            ['#181814', 43],
            ['#b4b2a7', 31],
        ] as const) {
            ctx.strokeStyle = color;
            ctx.lineWidth = thickness * unit;
            ctx.beginPath();
            ctx.ellipse(
                0,
                -(CHAIN.start + j * CHAIN.step) * unit,
                (broad ? 55 : 24) * unit,
                74 * unit,
                0,
                0,
                Math.PI * 2,
            );
            ctx.stroke();
        }
    }
    ctx.drawImage(img, -w / 2, -1.275 * w, w, w * 1.775);
    ctx.restore();
}

let cachedQr: { url: string; modules: ReturnType<typeof QRCode.create>['modules'] } | null = null;

export function qr(ctx: Ctx, url: string) {
    const [x, y, w] = LAYOUT.qr;
    const code =
        cachedQr?.url === url ? cachedQr : { url, modules: QRCode.create(url, { errorCorrectionLevel: 'M' }).modules };
    cachedQr = code;
    const { modules } = code;
    const quiet = 3;
    const cell = w / (modules.size + quiet * 2);
    ctx.fillStyle = '#fff';
    ctx.fillRect(x, y, w, w);
    ctx.fillStyle = '#000';
    for (let r = 0; r < modules.size; r++) {
        for (let c = 0; c < modules.size; c++) {
            if (modules.get(r, c)) {
                ctx.fillRect(
                    Math.floor(x + (c + quiet) * cell),
                    Math.floor(y + (r + quiet) * cell),
                    Math.ceil(cell),
                    Math.ceil(cell),
                );
            }
        }
    }
}

export type Painter = (seconds: number, reduced: boolean) => void;

const MAX_LINE = 1010;
const PAD = 0.23;
// A line keeps shrinking until it fits, so a roast that arrives is always shown...
const SMALLEST = 16;

export function prepareRoast(ctx: Ctx, packet: RoastPacket): Painter {
    const lines = [packet.setup, packet.beat, packet.punchline].map((text, i) => {
        const chars = Array.from(text.toUpperCase());
        ctx.save();
        let size = 46;
        ctx.font = `${size}px Soulcraft`;
        while (size > SMALLEST && ctx.measureText(chars.join('')).width * (1 + 2 * PAD) > MAX_LINE) {
            size -= 2;
            ctx.font = `${size}px Soulcraft`;
        }
        const width = ctx.measureText(chars.join('')).width + 2 * PAD * size;
        ctx.restore();
        const [x, y] = LAYOUT.lines[i];
        return { chars, width, size, x, y, start: TIMING.lines[i] };
    });
    return (seconds, reduced) => {
        if (seconds >= TIMING.clear) return;
        for (const { chars, width, size, x, y, start } of lines) {
            if (seconds < start) continue;
            const n = reduced
                ? chars.length
                : Math.min(chars.length, 1 + Math.floor(((seconds - start) * chars.length) / TIMING.lineDuration));
            const prefix = chars.slice(0, n).join('');
            const pad = PAD * size;
            const height = 1.02 * size;
            ctx.save();
            ctx.translate(x, y);
            ctx.rotate(-Math.PI / 90);
            ctx.translate(-width / 2, -height / 2);
            ctx.font = `${size}px Soulcraft`;
            ctx.textAlign = 'left';
            ctx.textBaseline = 'alphabetic';
            const w = ctx.measureText(prefix).width;
            ctx.fillStyle = YELLOW;
            ctx.fillRect(0, 0, n < chars.length ? w + pad + 14 : width, height);
            ctx.fillStyle = '#000';
            ctx.fillText(prefix, pad, 0.86 * size);
            if (n < chars.length) ctx.fillRect(pad + w + 4, height * 0.15, 4, height * 0.7);
            ctx.restore();
        }
    };
}

export function validRoast(packet: RoastPacket) {
    return [packet.setup, packet.beat, packet.punchline].every(
        (v, i) =>
            v.trim() === v &&
            v.length <= 30 &&
            v.split(/\s+/).length <= 6 &&
            /^[-a-zA-Z .!?,’'"“”]+$/.test(v) &&
            /[.!?]["”]?$/.test(v) &&
            (i > 0 || /\byou(?:r)?\b/i.test(v)),
    );
}
