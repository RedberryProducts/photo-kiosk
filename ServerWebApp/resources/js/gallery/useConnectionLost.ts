import { router } from '@inertiajs/react';
import type { Visit } from '@inertiajs/core';
import { useEffect, useRef, useState } from 'react';

type Attempt = { url: string } & Partial<Pick<Visit, 'replace' | 'preserveScroll' | 'preserveState'>>;

/**
 * Whether the gallery lost the connection on its way to another page (handoff screen 24), and a way to try that
 * page again, the way it was asked for. A visit that sets onNetworkError to return false, like a check in the
 * background, is left out, and only that page opening (or the browser going Back) ends the screen: a check in the
 * background never does.
 */
export function useConnectionLost(): { lost: boolean; retrying: boolean; retry: () => void } {
    const [failed, setFailed] = useState<Attempt | null>(null);
    const [retrying, setRetrying] = useState(false);
    const started = useRef<Attempt | null>(null);

    useEffect(() => {
        const offStart = router.on('start', (event) => {
            const visit = event.detail.visit;
            if (!visit.async) {
                const { replace, preserveScroll, preserveState } = visit;
                started.current = { url: visit.url.href, replace, preserveScroll, preserveState };
            }
        });
        const offError = router.on('networkError', (event) => {
            // Handled here, so Inertia doesn't also report it as an unhandled error.
            event.preventDefault();
            const url = (event.detail.error as { url?: string }).url ?? location.href;
            setFailed(started.current?.url === url ? started.current : { url });
            setRetrying(false);
        });
        const back = () => setFailed(null);
        window.addEventListener('popstate', back);

        return () => {
            offStart();
            offError();
            window.removeEventListener('popstate', back);
        };
    }, []);

    return {
        lost: failed !== null,
        retrying,
        retry: () => {
            // A press while the last try is on its way does nothing.
            if (failed !== null && !retrying) {
                const { url, ...options } = failed;
                setRetrying(true);
                router.visit(url, {
                    ...options,
                    onSuccess: () => setFailed(null),
                    // Whatever came back, even an error page, the guest may try again.
                    onFinish: () => setRetrying(false),
                });
            }
        },
    };
}
