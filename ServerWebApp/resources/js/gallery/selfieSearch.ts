/** What a selfie search can end in, besides finding the guest. */
export type SelfieIssue = 'unclear' | 'many' | 'file' | 'none' | 'down' | 'retry' | 'busy' | 'camera';

export type SelfieResult = { found: string } | { issue: SelfieIssue };

/** The longest edge a selfie is sent at: enough to find a face, and it keeps phone photos small. */
const SELFIE_EDGE = 1600;
const POLL_MS = 1500;
const POLL_TRIES = 40;

const ISSUES: Record<string, SelfieIssue> = {
    no_face: 'unclear',
    many_faces: 'many',
    unreadable: 'file',
    not_found: 'none',
    failed: 'retry',
};

/**
 * Turns a photo from the camera or the device into an upright JPEG no larger than SELFIE_EDGE, or null when the
 * browser can't open it. Re-encoding also drops the photo's location and other metadata before it leaves the phone.
 */
export async function prepareSelfie(file: Blob): Promise<Blob | null> {
    try {
        const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
        const scale = Math.min(1, SELFIE_EDGE / Math.max(bitmap.width, bitmap.height));
        const canvas = document.createElement('canvas');
        canvas.width = Math.round(bitmap.width * scale);
        canvas.height = Math.round(bitmap.height * scale);
        canvas.getContext('2d')?.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        bitmap.close();

        return await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.9));
    } catch {
        return null;
    }
}

/** Uploads a selfie and waits for the queue's answer. Aborting the signal cancels the search. */
export async function searchSelfie(selfieUrl: string, selfie: Blob, signal: AbortSignal): Promise<SelfieResult> {
    try {
        const form = new FormData();
        form.append('selfie', selfie, 'selfie.jpg');
        const started = await fetch(selfieUrl, { method: 'POST', body: form, headers: requestHeaders(), signal });
        if (!started.ok) {
            return { issue: issueOf(started.status) };
        }
        const { id } = (await started.json()) as { id: string };

        for (let tries = 0; tries < POLL_TRIES; tries++) {
            await wait(POLL_MS, signal);
            const response = await fetch(`${selfieUrl}/${id}`, { headers: requestHeaders(), signal });
            if (!response.ok) {
                return { issue: issueOf(response.status) };
            }
            const search = (await response.json()) as { status: string; url: string | null };
            if (search.status === 'found' && search.url) {
                return { found: search.url };
            }
            if (search.status !== 'pending') {
                return { issue: ISSUES[search.status] ?? 'retry' };
            }
        }
    } catch (error) {
        if (signal.aborted) {
            throw error;
        }
    }

    return { issue: 'retry' };
}

function issueOf(status: number): SelfieIssue {
    if (status === 404) {
        return 'down';
    }
    if (status === 422) {
        return 'file';
    }
    return status === 429 ? 'busy' : 'retry';
}

/** fetch doesn't send the CSRF cookie back by itself, so it goes in a header. */
function requestHeaders(): HeadersInit {
    const token = document.cookie
        .split('; ')
        .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);

    return { Accept: 'application/json', ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}) };
}

function wait(ms: number, signal: AbortSignal) {
    return new Promise<void>((resolve, reject) => {
        const timer = setTimeout(resolve, ms);
        signal.addEventListener(
            'abort',
            () => {
                clearTimeout(timer);
                reject(signal.reason);
            },
            { once: true },
        );
    });
}
