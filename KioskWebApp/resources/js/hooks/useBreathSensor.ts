import { useEffect } from 'react';

import { watchBreath } from '@/kiosk/breath';
import type { Kiosk } from '@/kiosk/engine';

import type { SimulationControls } from './useSimulation';

/** Starts a run when a guest blows into the real sensor, and shows the tap screen while it isn't answering. */
export function useBreathSensor(engine: Kiosk | null, live: boolean, { simulation, update }: SimulationControls) {
    useEffect(() => {
        if (!engine || !live) return;
        return watchBreath({
            idle: () => engine.screen === 'idle',
            onBlow: (band) => engine.trigger(band),
            onAvailable: (available) => {
                if (simulation.sensorAvailable !== available) update((s) => (s.sensorAvailable = available));
            },
        });
    }, [engine, live, simulation, update]);
}
