import { describe, expect, it } from 'vite-plus/test';

import { startupProblem } from './startup';

const cameraError = (name: string) => new DOMException('camera', name);

describe('startupProblem', () => {
    it('names the camera problem from the browser error', () => {
        expect(startupProblem('camera', cameraError('NotAllowedError'), true)).toBe('denied');
        expect(startupProblem('camera', cameraError('NotReadableError'), true)).toBe('busy');
        expect(startupProblem('camera', cameraError('NotFoundError'), true)).toBe('missing');
        expect(startupProblem('camera', new Error('odd'), true)).toBe('camera');
    });

    it('blames an insecure page before the camera error', () => {
        expect(startupProblem('camera', new TypeError('no mediaDevices'), false)).toBe('insecure');
    });

    it('reports asset and engine failures by step', () => {
        expect(startupProblem('assets', cameraError('NotAllowedError'), true)).toBe('assets');
        expect(startupProblem('engine', new Error('boom'), true)).toBe('unknown');
    });
});
