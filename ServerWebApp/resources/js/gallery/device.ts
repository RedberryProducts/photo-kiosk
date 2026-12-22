export type ShareOutcome = 'shared' | 'cancelled' | 'unsupported';

export async function shareFile(file: File): Promise<ShareOutcome> {
    if (typeof navigator.share !== 'function' || navigator.canShare?.({ files: [file] }) === false) {
        return 'unsupported';
    }

    try {
        await navigator.share({ files: [file] });

        return 'shared';
    } catch (error) {
        return error instanceof DOMException && error.name === 'AbortError' ? 'cancelled' : 'unsupported';
    }
}

export async function copyImage(file: File): Promise<boolean> {
    try {
        await navigator.clipboard.write([new ClipboardItem({ 'image/png': pngBlob(file) })]);

        return true;
    } catch {
        return false;
    }
}

export async function copyText(text: string): Promise<boolean> {
    try {
        await navigator.clipboard.writeText(text);

        return true;
    } catch {
        return false;
    }
}

async function pngBlob(file: File): Promise<Blob> {
    const bitmap = await createImageBitmap(file);
    const canvas = document.createElement('canvas');
    canvas.width = bitmap.width;
    canvas.height = bitmap.height;
    canvas.getContext('2d')?.drawImage(bitmap, 0, 0);
    bitmap.close();

    return new Promise((resolve, reject) => {
        canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('PNG export failed'))), 'image/png');
    });
}
