import { describe, expect, it } from 'vite-plus/test';

import { readKioskQuery } from './simulation';

describe('readKioskQuery', () => {
    it('treats the printer as offline when no printer is simulated', () => {
        expect(readKioskQuery('').simulation.printerOnline).toBe(false);
    });

    it('simulates a printer with ?printer=on', () => {
        expect(readKioskQuery('?printer=on').simulation.printerOnline).toBe(true);
    });
});
