import type { Simulation } from './devices';

export const NORMAL_SIMULATION: Simulation = {
    sensorAvailable: true,
    printerOnline: true,
    galleryFails: false,
    failNextCapture: false,
};

export interface KioskQuery {
    simulation: Simulation;
    liveCamera: boolean;
    dslrCamera: boolean;
    freezingCamera: boolean;
    liveGallery: boolean;
    livePrinter: boolean;
    liveSensor: boolean;
    developer: boolean;
}

export function readKioskQuery(search: string): KioskQuery {
    const params = new URLSearchParams(search);
    return {
        simulation: {
            ...NORMAL_SIMULATION,
            sensorAvailable: params.get('sensor') !== 'off',
            printerOnline: params.get('printer') !== 'off',
        },
        liveCamera: params.get('camera') !== 'demo',
        dslrCamera: params.get('camera') === 'dslr',
        freezingCamera: params.get('camera') === 'freeze',
        liveGallery: params.get('gallery') !== 'demo',
        livePrinter: params.get('printer') !== 'demo',
        liveSensor: !['off', 'demo'].includes(params.get('sensor') ?? ''),
        developer: params.has('dev'),
    };
}

export const SENSOR_BANDS = ['None', 'Low', 'Medium', 'High', 'Very high'] as const;

export const randomSensorBand = () => Math.floor(Math.random() * SENSOR_BANDS.length);

export const SCENARIOS = [
    ['normal', 'Normal run'],
    ['printer', 'Printer offline'],
    ['gallery', 'Gallery delayed'],
    ['capture', 'Capture fails'],
    ['group', 'No face tracking'],
    ['tap', 'Sensor unavailable'],
] as const;

export type Scenario = (typeof SCENARIOS)[number][0];

export interface ScenarioSetup {
    simulation: Simulation;
    tracking: boolean;
    startsWithTap: boolean;
}

export function setupFor(scenario: Scenario): ScenarioSetup {
    const simulation = { ...NORMAL_SIMULATION };
    if (scenario === 'printer') simulation.printerOnline = false;
    if (scenario === 'gallery') simulation.galleryFails = true;
    if (scenario === 'capture') simulation.failNextCapture = true;
    if (scenario === 'tap') simulation.sensorAvailable = false;
    return { simulation, tracking: scenario !== 'group', startsWithTap: scenario === 'tap' };
}
