const JPEG_QUALITY = 0.94;
const DOWNLOAD_URL_LIFETIME_MS = 1000;

export function loadImage(url: string, signal?: AbortSignal): Promise<HTMLImageElement> {
    signal?.throwIfAborted();
    const image = new Image();
    const cancel = () => image.removeAttribute('src');
    signal?.addEventListener('abort', cancel, { once: true });
    image.crossOrigin = 'anonymous';
    image.src = url;

    return image
        .decode()
        .then(() => image)
        .finally(() => signal?.removeEventListener('abort', cancel));
}

export function canvasFile(canvas: HTMLCanvasElement, name: string, quality = JPEG_QUALITY): Promise<File> {
    return new Promise((resolve, reject) => {
        canvas.toBlob(
            (blob) =>
                blob
                    ? resolve(new File([blob], name, { type: 'image/jpeg' }))
                    : reject(new Error('JPEG export failed')),
            'image/jpeg',
            quality,
        );
    });
}

export function blankCanvas(width: number, height: number): [HTMLCanvasElement, CanvasRenderingContext2D] {
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const context = canvas.getContext('2d');

    if (!context) {
        throw new Error('Canvas is not available');
    }

    return [canvas, context];
}

export function saveFile(file: File) {
    const url = URL.createObjectURL(file);
    const link = document.createElement('a');
    link.href = url;
    link.download = file.name;
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), DOWNLOAD_URL_LIFETIME_MS);
}
