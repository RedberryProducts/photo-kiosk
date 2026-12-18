import { describe, expect, it } from 'vite-plus/test';

import { readKioskQuery } from './simulation';

describe('readKioskQuery', () => {
    it('delivers to the server by default', () => {
        expect(readKioskQuery('').liveGallery).toBe(true);
    });

    it('keeps the demo gallery link with ?gallery=demo', () => {
        expect(readKioskQuery('?gallery=demo').liveGallery).toBe(false);
    });

    it('treats the printer as offline when no printer is simulated', () => {
        expect(readKioskQuery('').simulation.printerOnline).toBe(false);
    });

    it('simulates a printer with ?printer=on', () => {
        expect(readKioskQuery('?printer=on').simulation.printerOnline).toBe(true);
    });
});
