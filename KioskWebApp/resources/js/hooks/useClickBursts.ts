import { useEffect, useState } from 'react';

import type { Burst } from '@/kiosk/clickBurst';
import { BURST_DURATION_MS, createBurst } from '@/kiosk/clickBurst';

export function useClickBursts() {
    const [bursts, setBursts] = useState<Burst[]>([]);

    useEffect(() => {
        let nextId = 0;
        const timers = new Set<ReturnType<typeof setTimeout>>();
        const onPointerDown = (event: PointerEvent) => {
            const burst = createBurst(nextId++, event.clientX, event.clientY);
            setBursts((current) => [...current, burst]);
            const timer = setTimeout(() => {
                timers.delete(timer);
                setBursts((current) => current.filter(({ id }) => id !== burst.id));
            }, BURST_DURATION_MS);
            timers.add(timer);
        };
        addEventListener('pointerdown', onPointerDown, { capture: true });
        return () => {
            removeEventListener('pointerdown', onPointerDown, { capture: true });
            timers.forEach(clearTimeout);
        };
    }, []);

    return bursts;
}
