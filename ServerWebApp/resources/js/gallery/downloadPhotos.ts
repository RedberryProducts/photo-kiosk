import { photoFile } from './sharePhoto';
import type { SharedPhoto } from './sharePhoto';

const DELAY_BETWEEN_DOWNLOADS_MS = 400;

export async function downloadPhotos(photos: SharedPhoto[]): Promise<void> {
    for (const [index, photo] of photos.entries()) {
        if (index > 0) {
            await wait(DELAY_BETWEEN_DOWNLOADS_MS);
        }

        saveFile(await photoFile(photo));
    }
}

function saveFile(file: File) {
    const url = URL.createObjectURL(file);
    const link = document.createElement('a');
    link.href = url;
    link.download = file.name;
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function wait(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms));
}
