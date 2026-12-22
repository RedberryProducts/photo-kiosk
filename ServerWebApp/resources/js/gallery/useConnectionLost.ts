import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

/**
 * Whether the gallery lost the connection on its way to another page (handoff screen 24), and a way to try that
 * page again. A visit that sets onNetworkError to return false, like a check in the background, is left out.
 */
export function useConnectionLost(): { lost: boolean; retrying: boolean; retry: () => void } {
    const [failed, setFailed] = useState<string | null>(null);
    const [retrying, setRetrying] = useState(false);

    useEffect(() => {
        const offError = router.on('networkError', (event) => {
            // Handled here, so Inertia doesn't also report it as an unhandled error.
            event.preventDefault();
            setFailed((event.detail.error as { url?: string }).url ?? location.href);
            setRetrying(false);
        });
        const offSuccess = router.on('success', () => setFailed(null));

        return () => {
            offError();
            offSuccess();
        };
    }, []);

    return {
        lost: failed !== null,
        retrying,
        retry: () => {
            if (failed !== null) {
                setRetrying(true);
                router.visit(failed);
            }
        },
    };
}
