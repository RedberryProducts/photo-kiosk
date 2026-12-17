import { useEffect } from 'react';

import type { Kiosk } from '@/kiosk/engine';
import type { Screen } from '@/kiosk/flow';
import { randomSensorBand } from '@/kiosk/simulation';

const IDLE_BEFORE_REPLAY_MS = 2500;

export function useAutoReplay(engine: Kiosk | null, enabled: boolean, screen: Screen) {
    useEffect(() => {
        if (!engine || !enabled || screen !== 'idle') return;
        const timer = setTimeout(() => engine.trigger(randomSensorBand()), IDLE_BEFORE_REPLAY_MS);
        return () => clearTimeout(timer);
    }, [engine, enabled, screen]);
}
