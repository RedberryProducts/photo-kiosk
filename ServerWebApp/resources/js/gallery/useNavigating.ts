import { router } from '@inertiajs/react';
import { useEffect, useRef } from 'react';

/**
 * Whether a page the guest asked for is on its way. A check in the background waits for it: Inertia would cancel the
 * guest's own visit to make it.
 */
export function useNavigating(): { readonly current: boolean } {
    const navigating = useRef(false);

    useEffect(() => {
        const offStart = router.on('start', (event) => {
            if (!event.detail.visit.async) {
                navigating.current = true;
            }
        });
        const offFinish = router.on('finish', (event) => {
            if (!event.detail.visit.async) {
                navigating.current = false;
            }
        });

        return () => {
            offStart();
            offFinish();
        };
    }, []);

    return navigating;
}
