import type { Assets } from './assets';
import { BUDGET, LAYOUT, STAGE } from './content';
import type { Head } from './heads';
import { startHeadTracker } from './headTracker';
import { readMjpeg } from './mjpeg';

export type Moment = 'blow' | 'look' | 'reaction' | 'pose';

export interface Camera {
    readonly live: boolean;
    source(moment: Moment): CanvasImageSource | null;
    crowns(): Head[];
    track(on: boolean): void;
    stop(): void;
    /** Takes a photo with a camera whose preview freezes meanwhile. */
    still?(signal: AbortSignal): Promise<ImageBitmap>;
    /** When the preview last got a new picture, on the `performance.now()` clock. */
    lastFrameAt?(): number;
}

export interface Photo {
    blob: Blob;
    bitmap: ImageBitmap;
}

const DEMO: Record<Moment, string> = {
    blow: 'photo-blow',
    look: 'photo-look',
    reaction: 'photo-breakdown',
    pose: 'photo-cover-up',
};

export function demoCamera(assets: Assets): Camera {
    return {
        live: false,
        source: (moment) => assets.image(DEMO[moment]),
        crowns: () => LAYOUT.crowns.map(([x, y]) => [x, y]),
        track() {},
        stop() {},
    };
}

export async function liveCamera(): Promise<Camera> {
    const stream = await navigator.mediaDevices.getUserMedia({
        video: {
            width: { ideal: 1920 },
            height: { ideal: 1280 },
            facingMode: 'user',
        },
        audio: false,
    });
    const video = document.createElement('video');
    video.muted = true;
    video.playsInline = true;
    video.srcObject = stream;
    try {
        await video.play();
    } catch (error) {
        stream.getTracks().forEach((track) => track.stop());
        throw error;
    }
    const heads = startHeadTracker(() => video);

    return {
        live: true,
        source: () => (video.readyState >= 2 ? video : null),
        crowns: () => heads.heads(),
        track: (on) => heads.track(on),
        stop() {
            heads.stop();
            stream.getTracks().forEach((track) => track.stop());
        },
    };
}

const FREEZE = { shutterMs: 2000, photoMs: 2500, previewMs: 3000 } as const;

/** Freezes another camera at each photo like the DSLR does, to try the hold screen without one. */
export function freezingCamera(camera: Camera): Camera {
    let frozen: { picture: ImageBitmap | null; at: number } | null = null;
    const picture = async () => {
        const source = camera.source('pose');
        return source ? createImageBitmap(source) : null;
    };

    return {
        ...camera,
        source: (moment) => (frozen ? frozen.picture : camera.source(moment)),
        lastFrameAt: () => frozen?.at ?? performance.now(),
        async still(signal) {
            const freeze = { picture: await picture(), at: performance.now() };
            frozen = freeze;
            setTimeout(() => {
                if (frozen === freeze) frozen = null;
                freeze.picture?.close();
            }, FREEZE.previewMs);
            await new Promise((resolve) => setTimeout(resolve, FREEZE.shutterMs));
            const photo = await picture();
            await new Promise((resolve) => setTimeout(resolve, FREEZE.photoMs - FREEZE.shutterMs));
            if (signal.aborted) photo?.close();
            signal.throwIfAborted();
            if (!photo) throw new Error('Camera frame unavailable');
            return photo;
        },
    };
}

const PREVIEW_URL = '/api/camera-preview';
const RECONNECT_MS = 1000;
const KEPT_FRAMES = 8;

export function dslrCamera(): Camera {
    const abort = new AbortController();
    const frames: ImageBitmap[] = [];
    let pending: Uint8Array | null = null;
    let decoding = false;
    let frameAt = 0;

    const decode = async () => {
        if (decoding) return;
        decoding = true;
        while (pending && !abort.signal.aborted) {
            const jpeg = pending;
            pending = null;
            try {
                frames.push(await createImageBitmap(new Blob([jpeg as BlobPart], { type: 'image/jpeg' })));
                frameAt = performance.now();
                while (frames.length > KEPT_FRAMES) frames.shift()?.close();
            } catch (error) {
                console.warn('Camera preview frame unreadable', error);
            }
        }
        decoding = false;
    };

    const watch = async () => {
        while (!abort.signal.aborted) {
            try {
                const response = await fetch(PREVIEW_URL, { cache: 'no-store', signal: abort.signal });
                if (!response.ok || !response.body) throw new Error(`Camera preview failed with ${response.status}`);
                await readMjpeg(response.body, (jpeg) => {
                    pending = jpeg;
                    void decode();
                });
            } catch (error) {
                if (!abort.signal.aborted) console.warn('Camera preview interrupted', error);
            }
            await new Promise((resolve) => setTimeout(resolve, RECONNECT_MS));
        }
    };
    void watch();

    const latest = () => frames.at(-1) ?? null;
    const heads = startHeadTracker(latest);

    return {
        live: true,
        source: latest,
        crowns: () => heads.heads(),
        track: (on) => heads.track(on),
        stop() {
            abort.abort();
            heads.stop();
            frames.splice(0).forEach((frame) => frame.close());
        },
        still: dslrShot,
        lastFrameAt: () => frameAt,
    };
}

async function dslrShot(signal: AbortSignal): Promise<ImageBitmap> {
    const response = await fetch('/api/camera-shots', {
        method: 'POST',
        headers: { Accept: 'image/jpeg' },
        signal: AbortSignal.any([signal, AbortSignal.timeout(BUDGET.shotMs)]),
    });
    if (!response.ok) throw new Error(`Camera shot failed with ${response.status}`);
    return createImageBitmap(await response.blob());
}

function size(source: CanvasImageSource): [number, number] {
    if (source instanceof HTMLVideoElement) return [source.videoWidth, source.videoHeight];
    if (source instanceof HTMLImageElement) return [source.naturalWidth, source.naturalHeight];
    const { width, height } = source as { width: number; height: number };
    return [width, height];
}

export function drawCover(
    ctx: CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D,
    source: CanvasImageSource,
    mirrored: boolean,
    [x, y, w, h]: readonly number[] = [0, 0, STAGE.width, STAGE.height],
) {
    const [sw, sh] = size(source);
    if (!sw || !sh) return;
    const scale = Math.max(w / sw, h / sh);
    const cw = w / scale;
    const ch = h / scale;
    ctx.save();
    ctx.beginPath();
    ctx.rect(x, y, w, h);
    ctx.clip();
    if (mirrored) {
        ctx.translate(x + w, y);
        ctx.scale(-1, 1);
        ctx.translate(-x, -y);
    }
    ctx.drawImage(source, (sw - cw) / 2, (sh - ch) / 2, cw, ch, x, y, w, h);
    ctx.restore();
}

export async function capture(camera: Camera, moment: Moment, signal: AbortSignal): Promise<Photo> {
    if (!camera.still) return frame(camera.source(moment), camera.live);
    const still = await camera.still(signal);
    try {
        return await frame(still, false);
    } finally {
        still.close();
    }
}

async function frame(source: CanvasImageSource | null, mirrored: boolean): Promise<Photo> {
    if (!source) throw new Error('Camera frame unavailable');
    const [sw] = size(source);
    const width = Math.min(1800, sw);
    const height = Math.round((width * STAGE.height) / STAGE.width);
    const canvas = new OffscreenCanvas(width, height);
    const ctx = canvas.getContext('2d');
    if (!ctx) throw new Error('Canvas unavailable');
    drawCover(ctx, source, mirrored, [0, 0, width, height]);
    const blob = await canvas.convertToBlob({
        type: 'image/jpeg',
        quality: 0.94,
    });
    return { blob, bitmap: await createImageBitmap(canvas) };
}
