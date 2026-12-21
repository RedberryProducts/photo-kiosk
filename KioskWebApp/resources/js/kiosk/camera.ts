import type { Assets } from './assets';
import { BUDGET, LAYOUT, STAGE } from './content';
import { startHeadTracker } from './headTracker';

export type Moment = 'blow' | 'look' | 'reaction' | 'pose';

export interface Camera {
    readonly live: boolean;
    source(moment: Moment): CanvasImageSource | null;
    crowns(): [number, number][];
    track(on: boolean): void;
    stop(): void;
    /** A separate camera that takes the photos, while `source` keeps showing the preview. */
    still?(signal: AbortSignal): Promise<ImageBitmap>;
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
    const heads = startHeadTracker(video);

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

// The DSLR is driven by the kiosk's Go server through gphoto2; the browser only asks for each photo.
export function withDslr(camera: Camera): Camera {
    return { ...camera, still: dslrShot };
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
