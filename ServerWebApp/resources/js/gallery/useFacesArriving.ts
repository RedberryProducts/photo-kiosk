import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { useNavigating } from './useNavigating';

/** How often, and for how long, a visit whose photos are still being recognized checks for its faces. */
const CHECK_MS = 3000;
const GIVE_UP_MS = 2 * 60 * 1000;

/**
 * While a visit's photos wait for recognition (a guest scanning the QR code straight after their turn), the page
 * reloads its faces now and then, so "Which one are you?" appears without a reload. It answers whether the faces
 * may still arrive: false once recognition is done, or after two minutes of checking.
 */
export function useFacesArriving(recognizing: boolean): boolean {
    const navigating = useNavigating();
    const [gaveUp, setGaveUp] = useState(false);

    useEffect(() => {
        if (!recognizing) {
            return;
        }
        let checking = false;
        let cancel: (() => void) | undefined;
        const timer = window.setInterval(() => {
            if (document.visibilityState === 'visible' && !navigating.current && !checking) {
                checking = true;
                router.reload({
                    onCancelToken: (token) => {
                        cancel = () => token.cancel();
                    },
                    onFinish: () => {
                        checking = false;
                        cancel = undefined;
                    },
                    only: ['people', 'faces'],
                    // A check in the background that can't get through, or gets an error page, just tries again later.
                    onNetworkError: () => false,
                    onHttpException: () => false,
                });
            }
        }, CHECK_MS);
        const stop = window.setTimeout(() => {
            window.clearInterval(timer);
            setGaveUp(true);
        }, GIVE_UP_MS);

        return () => {
            window.clearInterval(timer);
            window.clearTimeout(stop);
            cancel?.();
        };
    }, [recognizing, navigating]);

    return recognizing && !gaveUp;
}
