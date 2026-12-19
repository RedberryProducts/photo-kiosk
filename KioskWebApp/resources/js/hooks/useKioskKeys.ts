import { useEffect } from 'react';

import { LAYOUT } from '@/kiosk/content';
import type { Kiosk } from '@/kiosk/engine';

const SENSOR_KEY = /^[0-4]$/;
const TAP_KEYS = new Set([' ', 'Enter']);

function cameFromButton(event: KeyboardEvent) {
    return event.target instanceof Element && event.target.closest('button') !== null;
}

export function useKioskKeys(engine: Kiosk | null) {
    useEffect(() => {
        if (!engine) return;
        const onKey = (event: KeyboardEvent) => {
            if (cameFromButton(event) && TAP_KEYS.has(event.key)) return;
            if (SENSOR_KEY.test(event.key)) engine.trigger(Number(event.key));
            else if (TAP_KEYS.has(event.key)) {
                event.preventDefault();
                if (engine.offersBoard) engine.tap(LAYOUT.boardButton[0], LAYOUT.boardButton[1]);
                else if (engine.screen === 'qr' || engine.screen === 'board') engine.tap(...LAYOUT.button);
                else engine.trigger(null);
            } else if (event.key === 'ArrowRight') engine.flip(1);
            else if (event.key === 'ArrowLeft') engine.flip(-1);
            else if (event.key === 'Escape') engine.discard();
        };
        addEventListener('keydown', onKey);
        return () => removeEventListener('keydown', onKey);
    }, [engine]);
}
