import { TIMING } from './content';
import type { Screen } from './flow';

export interface Moment {
    screen: Screen;
    time: number | null;
}

export const GUEST_STAGES = [
    ['01', 'Idle'],
    ['02', 'The blow'],
    ['03', 'The comeback'],
    ['04', 'The hit + roast'],
    ['05', 'The cover-up'],
    ['06', 'Photos + print'],
    ['07', 'The pickup'],
] as const;

const RUN_STAGE_STARTS = [0, TIMING.turn, TIMING.hit, TIMING.clear, TIMING.portrait];
const PHOTO_SCREENS: Screen[] = ['prep', 'print', 'qr'];

export function stageIndexOf({ screen, time }: Moment): number | null {
    if (screen === 'idle') return 0;
    if (screen === 'pickup' || screen === 'board') return 6;
    if (PHOTO_SCREENS.includes(screen)) return 5;
    if (screen !== 'run' || time === null) return null;
    return RUN_STAGE_STARTS.filter((start) => time >= start).length;
}

const SCREEN_NAMES: Partial<Record<Screen, string>> = {
    idle: 'Idle · waiting for one blow',
    prep: 'Getting your photos ready',
    print: 'Printing the Damage Report',
    pickup: 'Pick up the pieces',
    board: 'Leaderboard',
    qr: 'Printer offline · on-screen QR',
    queued: 'Gallery delayed · booth code',
    fail: 'Capture failed',
    retry: 'One more take',
    cleared: 'Session cleared',
    service: 'Service · taking a break',
};

const RUN_LABELS: [until: number, label: (time: number) => string][] = [
    [TIMING.turn, () => 'The blow · sensor line'],
    [TIMING.eeny, () => 'My turn.'],
    [TIMING.meeny, () => 'Eeny,'],
    [TIMING.miney, () => 'Meeny,'],
    [TIMING.hit, () => 'Miney…'],
    [TIMING.youUntil, () => 'YOU! · impact'],
    [TIMING.candid, () => 'Roast typing'],
    [TIMING.clear, () => `Candid captured at ${TIMING.candid} s`],
    [TIMING.counts[0], () => 'Anyway. Crack a smile.'],
    [TIMING.portrait, (time) => `Countdown ${TIMING.portrait - Math.floor(time)}`],
];

export function describeMoment({ screen, time }: Moment) {
    if (screen !== 'run' || time === null) return SCREEN_NAMES[screen] ?? screen;
    const match = RUN_LABELS.find(([until]) => time < until);
    return match ? match[1](time) : 'Portrait captured · photo pair';
}

export function sessionTimeOf({ screen, time }: Moment) {
    return screen === 'run' || screen === 'prep' ? time : null;
}

export function sessionProgress(moment: Moment) {
    const time = sessionTimeOf(moment);
    return time === null ? 0 : Math.min(1, time / TIMING.release);
}
