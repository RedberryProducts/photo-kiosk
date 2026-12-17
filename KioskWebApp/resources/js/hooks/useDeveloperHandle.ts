import { useEffect } from 'react';

import type { Kiosk } from '@/kiosk/engine';

export function useDeveloperHandle(engine: Kiosk | null, enabled: boolean) {
    useEffect(() => {
        if (!enabled || !engine) return;
        const handle = window as Window & { kiosk?: Kiosk };
        handle.kiosk = engine;
        return () => {
            if (handle.kiosk === engine) delete handle.kiosk;
        };
    }, [engine, enabled]);
}
