import { router } from '@inertiajs/react';
import { echo, echoIsConfigured } from '@laravel/echo-react';
import { useEffect } from 'react';

import { SETUP_RETRY_MS } from '@/kiosk/content';
import type { KioskSetup } from '@/kiosk/setup';

function recheck() {
    router.reload({ only: ['setup'] });
}

export function useKioskActivation({ status, kiosk_id: kioskId }: KioskSetup) {
    const pushed = echoIsConfigured();

    useEffect(() => {
        if (kioskId === undefined) return;
        if (!pushed) {
            console.warn('Set VITE_REVERB_APP_KEY so this kiosk hears when it is attached to an event.');
            return;
        }

        const name = `kiosk.${kioskId}.activation`;
        echo().private(name).subscribed(recheck).listen('.kiosk.assigned', recheck);

        return () => echo().leave(name);
    }, [kioskId, pushed]);

    useEffect(() => {
        if (pushed && status !== 'offline') return;
        const retry = setInterval(recheck, SETUP_RETRY_MS);
        return () => clearInterval(retry);
    }, [status, pushed]);
}
