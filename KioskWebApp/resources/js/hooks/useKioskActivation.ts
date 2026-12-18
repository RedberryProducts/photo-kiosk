import { router } from '@inertiajs/react';
import { echo, echoIsConfigured } from '@laravel/echo-react';
import { useEffect } from 'react';

import { SETUP_RETRY_MS } from '@/kiosk/content';
import type { KioskSetup } from '@/kiosk/setup';

function recheck() {
    router.reload({ only: ['setup'] });
}

export function useKioskActivation({ status, kiosk_id: kioskId }: KioskSetup) {
    useEffect(() => {
        if (kioskId === undefined) return;
        if (!echoIsConfigured()) {
            console.warn('Set VITE_REVERB_APP_KEY so this kiosk hears when it is attached to an event.');
            return;
        }

        const name = `kiosk.${kioskId}`;
        let joined = false;
        echo()
            .private(name)
            .subscribed(() => {
                if (joined) recheck();
                joined = true;
            })
            .listen('.kiosk.assigned', recheck);

        return () => echo().leave(name);
    }, [kioskId]);

    useEffect(() => {
        if (status !== 'offline') return;
        const retry = setTimeout(recheck, SETUP_RETRY_MS);
        return () => clearTimeout(retry);
    }, [status]);
}
