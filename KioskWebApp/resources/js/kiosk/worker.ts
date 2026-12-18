// In dev the page is served by the Go server and scripts by Vite on another port; browsers refuse
// cross-origin worker scripts, so such a worker is started from a same-origin blob that imports it.
export function workerBootstrap(url: string, origin: string): string | null {
    return new URL(url, origin).origin === origin ? null : `import ${JSON.stringify(url)};`;
}

export function startModuleWorker(url: string): Worker {
    const bootstrap = workerBootstrap(url, location.origin);
    if (!bootstrap) return new Worker(url, { type: 'module' });
    return new Worker(URL.createObjectURL(new Blob([bootstrap], { type: 'text/javascript' })), { type: 'module' });
}
