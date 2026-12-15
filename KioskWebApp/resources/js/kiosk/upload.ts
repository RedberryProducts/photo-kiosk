export interface UploadResult {
    shareUrl: string;
}

export type UploadPhoto = (photo: Blob, onProgress: (fraction: number) => void) => Promise<UploadResult>;

const DURATION_MS = 2500;
const STEP_MS = 100;

// Stub until the server upload API exists; the real implementation replaces only this function.
export const uploadPhoto: UploadPhoto = (_photo, onProgress) =>
    new Promise((resolve) => {
        let elapsed = 0;
        onProgress(0);

        const timer = setInterval(() => {
            elapsed += STEP_MS;
            onProgress(Math.min(elapsed / DURATION_MS, 1));

            if (elapsed >= DURATION_MS) {
                clearInterval(timer);
                resolve({ shareUrl: 'https://example.invalid/p/DEMO' });
            }
        }, STEP_MS);
    });
