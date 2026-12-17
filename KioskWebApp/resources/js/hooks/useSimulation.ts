import { useCallback, useRef, useState } from 'react';

import type { Simulation } from '@/kiosk/devices';

export interface SimulationControls {
    simulation: Simulation;
    tracking: { current: boolean };
    version: number;
    update: (change: (simulation: Simulation, tracking: { current: boolean }) => void) => void;
}

export function useSimulation(initial: Simulation): SimulationControls {
    const [simulation] = useState<Simulation>(() => ({ ...initial }));
    const tracking = useRef(true);
    const [version, setVersion] = useState(0);
    const update = useCallback<SimulationControls['update']>(
        (change) => {
            change(simulation, tracking);
            setVersion((n) => n + 1);
        },
        [simulation],
    );
    return { simulation, tracking, version, update };
}
