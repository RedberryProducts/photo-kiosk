import { useCallback, useState } from 'react';

import type { Assets } from '@/kiosk/assets';
import type { Kiosk } from '@/kiosk/engine';
import type { Scenario } from '@/kiosk/simulation';
import { randomSensorBand, setupFor } from '@/kiosk/simulation';

import type { SimulationControls } from './useSimulation';

const TAP_DELAY_MS = 1500;

export interface Toggle {
    label: string;
    on: boolean;
    flip: () => void;
}

export function useFlowControls(engine: Kiosk | null, assets: Assets | null, controls: SimulationControls) {
    const { simulation, tracking, update } = controls;
    const [autoReplay, setAutoReplay] = useState(false);

    const startRun = useCallback(
        (band: number | null) => {
            if (!engine) return;
            engine.reset();
            engine.trigger(band);
        },
        [engine],
    );

    const runScenario = useCallback(
        (scenario: Scenario) => {
            if (!engine) return;
            const setup = setupFor(scenario);
            engine.reset();
            update((current, currentTracking) => {
                Object.assign(current, setup.simulation);
                currentTracking.current = setup.tracking;
            });
            if (!setup.startsWithTap) return engine.trigger(randomSensorBand());
            setTimeout(() => engine.screen === 'idle' && engine.trigger(null), TAP_DELAY_MS);
        },
        [engine, update],
    );

    const toggles: Toggle[] =
        engine && assets
            ? [
                  {
                      label: 'Sensor',
                      on: simulation.sensorAvailable,
                      flip: () => update((s) => (s.sensorAvailable = !s.sensorAvailable)),
                  },
                  {
                      label: 'Printer',
                      on: simulation.printerOnline,
                      flip: () => update((s) => (s.printerOnline = !s.printerOnline)),
                  },
                  {
                      label: 'Gallery fails',
                      on: simulation.galleryFails,
                      flip: () => update((s) => (s.galleryFails = !s.galleryFails)),
                  },
                  {
                      label: 'Fail next capture',
                      on: simulation.failNextCapture,
                      flip: () => update((s) => (s.failNextCapture = !s.failNextCapture)),
                  },
                  {
                      label: 'Face tracking',
                      on: tracking.current,
                      flip: () => update((_, t) => (t.current = !t.current)),
                  },
                  {
                      label: 'Reduce motion',
                      on: engine.options.reduced,
                      flip: () => update(() => (engine.options.reduced = !engine.options.reduced)),
                  },
                  {
                      label: 'Sound',
                      on: !assets.muted,
                      flip: () => update(() => (assets.muted = !assets.muted)),
                  },
                  {
                      label: 'Auto-replay',
                      on: autoReplay,
                      flip: () => setAutoReplay((on) => !on),
                  },
              ]
            : [];

    return { startRun, runScenario, toggles, autoReplay };
}
