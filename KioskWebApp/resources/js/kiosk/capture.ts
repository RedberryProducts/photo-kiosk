const PLATE_WIDTH = 1220;
const PLATE_HEIGHT = 640;

function toJpeg(canvas: HTMLCanvasElement): Promise<Blob> {
    return new Promise((resolve, reject) => {
        canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('Canvas export failed'))), 'image/jpeg', 0.92);
    });
}

// Mirrored so the saved photo matches the mirrored preview the guest posed in front of.
// Async so a synchronous canvas or drawImage error becomes a rejection the caller's fallback can catch.
export async function frameToBlob(video: HTMLVideoElement): Promise<Blob> {
    const canvas = document.createElement('canvas');
    canvas.width = video.videoWidth;
    canvas.height = video.videoHeight;
    const ctx = canvas.getContext('2d');

    if (!ctx) {
        throw new Error('No 2D canvas context');
    }

    ctx.translate(canvas.width, 0);
    ctx.scale(-1, 1);
    ctx.drawImage(video, 0, 0);

    return toJpeg(canvas);
}

// Stands in for the photo when there is no camera, labelled like the design's empty Review slot.
export function placeholderBlob(): Promise<Blob> {
    const canvas = document.createElement('canvas');
    canvas.width = PLATE_WIDTH;
    canvas.height = PLATE_HEIGHT;
    const ctx = canvas.getContext('2d');

    if (ctx) {
        ctx.fillStyle = '#2A2A2A';
        ctx.fillRect(0, 0, PLATE_WIDTH, PLATE_HEIGHT);
        ctx.fillStyle = '#BDBDBD';
        // Review shows this at about 0.8 scale, so 19px lands near the design's 15px label.
        ctx.font = '19px Sora, sans-serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText('Captured photo', PLATE_WIDTH / 2, PLATE_HEIGHT / 2);
    }

    return toJpeg(canvas);
}
