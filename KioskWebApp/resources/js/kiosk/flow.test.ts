import { describe, expect, it } from 'vite-plus/test';

import type { FlowEvent, FlowState } from './flow';
import { flow, initialFlow } from './flow';

const play = (events: FlowEvent[], from: FlowState = initialFlow) => events.reduce(flow, from);
const start: FlowEvent = { type: 'start', session: 1 };

describe('flow', () => {
    it('runs a guest from the blow to the pickup and back to idle', () => {
        const events: FlowEvent[] = [
            start,
            { type: 'portraitTaken', session: 1 },
            { type: 'printAccepted', session: 1 },
            { type: 'printDelivered', session: 1 },
            { type: 'timeout' },
        ];
        const screens = events.map((_, i) => play(events.slice(0, i + 1)).screen);
        expect(screens).toEqual(['run', 'prep', 'print', 'pickup', 'idle']);
    });

    it('shows the leaderboard after the pickup until it times out or the guest is done', () => {
        const pickup = play([start, { type: 'printAccepted', session: 1 }, { type: 'printDelivered', session: 1 }]);
        const board = flow(pickup, { type: 'showBoard', session: 1 });
        expect(board.screen).toBe('board');
        expect(flow(board, { type: 'timeout' }).screen).toBe('idle');
        expect(flow(board, { type: 'done' }).screen).toBe('idle');
        expect(flow(pickup, { type: 'showBoard', session: 2 })).toBe(pickup);
        expect(flow(play([start]), { type: 'showBoard', session: 1 }).screen).toBe('run');
    });

    it('only starts from idle', () => {
        const printing = play([start, { type: 'printAccepted', session: 1 }]);
        expect(flow(printing, { type: 'start', session: 2 })).toBe(printing);
        expect(play([start], { screen: 'service' }).screen).toBe('service');
    });

    it('falls back to the QR when the printer is offline, and Done or the timer ends it', () => {
        const qr = play([start, { type: 'portraitTaken', session: 1 }, { type: 'printerOffline', session: 1 }]);
        expect(qr.screen).toBe('qr');
        expect(flow(qr, { type: 'done' }).screen).toBe('idle');
        expect(flow(qr, { type: 'timeout' }).screen).toBe('idle');
    });

    it('shows the booth code when the gallery fails', () => {
        expect(play([start, { type: 'galleryFailed', session: 1 }]).screen).toBe('queued');
    });

    it('gives a failed capture one retry, then gives up', () => {
        const failed = play([start, { type: 'captureFailed', session: 1 }]);
        expect(failed.screen).toBe('fail');
        const retry = flow(failed, { type: 'timeout' });
        expect(retry.screen).toBe('retry');
        const running = flow(retry, { type: 'timeout' });
        expect(running).toEqual({ screen: 'run', session: 1, retried: true });
        const again = flow(running, { type: 'captureFailed', session: 1 });
        expect(again.screen).toBe('fail');
        expect(flow(again, { type: 'timeout' }).screen).toBe('idle');
    });

    it('lets guests discard only during the run', () => {
        expect(play([start, { type: 'discard' }]).screen).toBe('cleared');
        const printing = play([start, { type: 'printAccepted', session: 1 }]);
        expect(flow(printing, { type: 'discard' })).toBe(printing);
    });

    it('ignores results from a session that has ended', () => {
        const second = play([start, { type: 'reset' }, { type: 'start', session: 2 }]);
        expect(flow(second, { type: 'printerOffline', session: 1 })).toBe(second);
        expect(flow(second, { type: 'portraitTaken', session: 2 }).screen).toBe('prep');
    });

    it('refuses jumps that skip a step', () => {
        const run = play([start]);
        expect(flow(run, { type: 'printDelivered', session: 1 })).toBe(run);
        expect(flow(run, { type: 'timeout' })).toBe(run);
        const pickup = play([start, { type: 'printAccepted', session: 1 }, { type: 'printDelivered', session: 1 }]);
        expect(flow(pickup, { type: 'portraitTaken', session: 1 })).toBe(pickup);
    });

    it('enters and leaves service mode from anywhere', () => {
        const service = flow(play([start]), { type: 'service', on: true });
        expect(service).toEqual({ screen: 'service' });
        expect(flow(service, { type: 'service', on: false }).screen).toBe('idle');
        const idle = play([]);
        expect(flow(idle, { type: 'service', on: false })).toBe(idle);
    });
});
