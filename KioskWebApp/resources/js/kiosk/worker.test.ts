import { describe, expect, it } from 'vite-plus/test';

import { workerBootstrap } from './worker';

describe('workerBootstrap', () => {
    it('loads a same-origin worker directly', () => {
        expect(workerBootstrap('/build/assets/yunet.worker-abc.js', 'http://localhost:8000')).toBeNull();
    });

    it('wraps a worker served from another origin in a module import', () => {
        const url = 'http://localhost:5173/resources/js/kiosk/yunet.worker.ts?worker_file&type=module';
        expect(workerBootstrap(url, 'http://localhost:8000')).toBe(`import ${JSON.stringify(url)};`);
    });
});
