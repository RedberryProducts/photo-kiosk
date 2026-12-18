export type SharedPhoto = {
    url: string;
    filename: string;
};

export type ShareOutcome = 'shared' | 'cancelled' | 'unsupported';

const files = new Map<string, Promise<File>>();

export function photoFile(photo: SharedPhoto): Promise<File> {
    const cached = files.get(photo.url);

    if (cached) {
        return cached;
    }

    const file = loadFile(photo);
    files.set(photo.url, file);
    file.catch(() => files.delete(photo.url));

    return file;
}

async function loadFile(photo: SharedPhoto): Promise<File> {
    const response = await fetch(photo.url);

    if (!response.ok) {
        throw new Error(`Could not load ${photo.url}: ${response.status}`);
    }

    const blob = await response.blob();

    return new File([blob], photo.filename, { type: blob.type || 'image/jpeg' });
}

export function canShareFile(file: File | null): file is File {
    return file !== null && typeof navigator.share === 'function' && navigator.canShare?.({ files: [file] }) === true;
}

export async function shareFile(file: File): Promise<ShareOutcome> {
    try {
        await navigator.share({ files: [file] });

        return 'shared';
    } catch (error) {
        return isAbort(error) ? 'cancelled' : 'unsupported';
    }
}

function isAbort(error: unknown): boolean {
    return error instanceof DOMException && error.name === 'AbortError';
}
