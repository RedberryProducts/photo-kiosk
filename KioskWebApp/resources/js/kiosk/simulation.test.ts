import { describe, expect, it } from 'vite-plus/test';

import { readKioskQuery } from './simulation';

describe('readKioskQuery', () => {
    it('delivers to the server by default', () => {
        expect(readKioskQuery('').liveGallery).toBe(true);
    });

    it('keeps the demo gallery link with ?gallery=demo', () => {
        expect(readKioskQuery('?gallery=demo').liveGallery).toBe(false);
    });

    it('prints on the real printer by default', () => {
        expect(readKioskQuery('').livePrinter).toBe(true);
    });

    it('fakes the printer with ?printer=demo', () => {
        expect(readKioskQuery('?printer=demo').livePrinter).toBe(false);
    });

    it('takes photos with the webcam by default', () => {
        expect(readKioskQuery('').dslrCamera).toBe(false);
    });

    it('uses the DSLR for the preview and the photos with ?camera=dslr', () => {
        expect(readKioskQuery('?camera=dslr')).toMatchObject({ dslrCamera: true, liveCamera: true });
    });

    it('freezes the webcam at each photo like the DSLR with ?camera=freeze', () => {
        expect(readKioskQuery('').freezingCamera).toBe(false);
        expect(readKioskQuery('?camera=freeze')).toMatchObject({
            freezingCamera: true,
            liveCamera: true,
            dslrCamera: false,
        });
    });

    it('reads the real alcohol sensor unless it is off or faked', () => {
        expect(readKioskQuery('').liveSensor).toBe(true);
        expect(readKioskQuery('?sensor=demo')).toMatchObject({
            liveSensor: false,
            simulation: { sensorAvailable: true },
        });
        expect(readKioskQuery('?sensor=off')).toMatchObject({
            liveSensor: false,
            simulation: { sensorAvailable: false },
        });
    });
});
