import { useEffect } from 'react';

import type { Kiosk } from '@/kiosk/engine';

export function useDeveloperHandle(engine: Kiosk | null, enabled: boolean) {
    useEffect(() => {
        if (enabled && engine) Object.assign(window, { kiosk: engine });
    }, [engine, enabled]);
}
