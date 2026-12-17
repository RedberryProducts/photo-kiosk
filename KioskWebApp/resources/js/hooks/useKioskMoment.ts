import { useEffect, useState } from 'react';

import type { Kiosk } from '@/kiosk/engine';
import type { Moment } from '@/kiosk/timeline';

const TENTHS = 10;

function momentOf(engine: Kiosk): Moment {
    const elapsed = engine.elapsed();
    return { screen: engine.screen, time: elapsed === null ? null : Math.round(elapsed * TENTHS) / TENTHS };
}

export function useKioskMoment(engine: Kiosk | null): Moment {
    const [moment, setMoment] = useState<Moment>({ screen: 'idle', time: null });

    useEffect(() => {
        if (!engine) return;
        let frame = 0;
        const watch = () => {
            const next = momentOf(engine);
            setMoment((current) => (current.screen === next.screen && current.time === next.time ? current : next));
            frame = requestAnimationFrame(watch);
        };
        frame = requestAnimationFrame(watch);
        return () => cancelAnimationFrame(frame);
    }, [engine]);

    return moment;
}
