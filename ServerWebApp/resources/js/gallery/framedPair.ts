import type { SharedPhoto } from './sharePhoto';

const FRAME = { width: 1080, height: 1920, overlay: '/gallery/frame.png' };
const SLOT = { x: 60, width: 960, height: 640 };
const SLOT_TOPS = [265, 1020];
const JPEG_QUALITY = 0.94;

export const FRAMED_FILENAME = 'wrecking-ball-2026.jpg';

export async function composeFramedPair(before: SharedPhoto, after: SharedPhoto): Promise<Blob> {
    const [beforeImage, afterImage, overlay] = await Promise.all([
        loadImage(before.url),
        loadImage(after.url),
        loadImage(FRAME.overlay),
    ]);
    const canvas = document.createElement('canvas');
    canvas.width = FRAME.width;
    canvas.height = FRAME.height;
    const ctx = canvas.getContext('2d');

    if (!ctx) {
        throw new Error('Canvas is unavailable');
    }

    ctx.fillStyle = '#000';
    ctx.fillRect(0, 0, FRAME.width, FRAME.height);
    drawInSlot(ctx, beforeImage, SLOT_TOPS[0]);
    drawInSlot(ctx, afterImage, SLOT_TOPS[1]);
    ctx.drawImage(overlay, 0, 0, FRAME.width, FRAME.height);

    return toJpeg(canvas);
}

function drawInSlot(ctx: CanvasRenderingContext2D, image: HTMLImageElement, top: number) {
    const scale = Math.min(SLOT.width / image.naturalWidth, SLOT.height / image.naturalHeight);
    const width = image.naturalWidth * scale;
    const height = image.naturalHeight * scale;

    ctx.drawImage(image, SLOT.x + (SLOT.width - width) / 2, top + (SLOT.height - height) / 2, width, height);
}

function loadImage(url: string): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
        const image = new Image();
        image.crossOrigin = 'anonymous';
        image.onload = () => resolve(image);
        image.onerror = () => reject(new Error(`Could not load ${url}`));
        image.src = url;
    });
}

function toJpeg(canvas: HTMLCanvasElement): Promise<Blob> {
    return new Promise((resolve, reject) => {
        canvas.toBlob(
            (blob) => (blob ? resolve(blob) : reject(new Error('JPEG export failed'))),
            'image/jpeg',
            JPEG_QUALITY,
        );
    });
}
