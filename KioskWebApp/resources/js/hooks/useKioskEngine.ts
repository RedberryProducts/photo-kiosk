import { useEffect, useRef, useState } from 'react';

import type { Assets } from '@/kiosk/assets';
import { loadAssets } from '@/kiosk/assets';
import type { Camera } from '@/kiosk/camera';
import { demoCamera, liveCamera } from '@/kiosk/camera';
import type { Simulation } from '@/kiosk/devices';
import { simulatedDevices } from '@/kiosk/devices';
import { browserStorage, createPrintOutbox, sendPrintReport } from '@/kiosk/printOutbox';
import { Kiosk } from '@/kiosk/engine';
import { fitCanvasToBox } from '@/kiosk/stage';

export type BoothStatus = 'loading' | 'ready' | 'error';

interface Booth {
    engine: Kiosk;
    assets: Assets;
}

interface Options {
    simulation: Simulation;
    tracking?: { current: boolean };
    liveCamera?: boolean;
    liveGallery?: boolean;
    livePrinter?: boolean;
    developer?: boolean;
    fitTo: 'window' | 'container';
}

async function openCamera(assets: Assets, live: boolean, tracking?: { current: boolean }): Promise<Camera> {
    const camera = live ? await liveCamera() : demoCamera(assets);
    if (!tracking) return camera;
    const crowns = camera.crowns.bind(camera);
    return { ...camera, crowns: () => (tracking.current ? crowns() : []) };
}

function prefersReducedMotion() {
    return matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export function useKioskEngine({
    simulation,
    tracking,
    liveCamera: live = false,
    liveGallery = false,
    livePrinter = false,
    developer = false,
    fitTo,
}: Options) {
    const canvasRef = useRef<HTMLCanvasElement>(null);
    const containerRef = useRef<HTMLDivElement>(null);
    const [booth, setBooth] = useState<Booth | null>(null);
    const [status, setStatus] = useState<BoothStatus>('loading');

    useEffect(() => {
        const canvas = canvasRef.current;
        const ctx = canvas?.getContext('2d');
        const container = containerRef.current;
        if (!canvas || !ctx || (fitTo === 'container' && !container)) return;

        const fit = () => {
            if (fitTo === 'window') return fitCanvasToBox(canvas, ctx, innerWidth, innerHeight);
            const box = container!.getBoundingClientRect();
            fitCanvasToBox(canvas, ctx, box.width, box.height);
        };
        const resize = new ResizeObserver(fit);
        if (fitTo === 'window') addEventListener('resize', fit);
        else resize.observe(container!);
        fit();

        let frame = 0;
        let stopped = false;
        let stopCamera = () => {};
        const storage = liveGallery ? browserStorage() : undefined;
        const printReports = storage ? createPrintOutbox(storage, sendPrintReport) : undefined;
        const stopPrintReports = printReports?.start();

        const start = async () => {
            const assets = await loadAssets();
            if (stopped) return;
            const camera = await openCamera(assets, live, tracking);
            stopCamera = () => camera.stop();
            if (stopped) return stopCamera();
            const devices = simulatedDevices(simulation, liveGallery, livePrinter, printReports);
            const engine = new Kiosk(ctx, assets, camera, devices, {
                reduced: prefersReducedMotion(),
                sim: simulation,
                developer,
            });
            stopCamera = () => {
                engine.reset();
                camera.stop();
            };
            setBooth({ engine, assets });
            setStatus('ready');
            const loop = (now: number) => {
                engine.frame(now);
                frame = requestAnimationFrame(loop);
            };
            frame = requestAnimationFrame(loop);
        };

        start().catch((error: unknown) => {
            console.error(error);
            setStatus('error');
        });

        return () => {
            stopped = true;
            cancelAnimationFrame(frame);
            resize.disconnect();
            removeEventListener('resize', fit);
            stopPrintReports?.();
            stopCamera();
        };
    }, [simulation, tracking, live, liveGallery, livePrinter, developer, fitTo]);

    return { canvasRef, containerRef, engine: booth?.engine ?? null, assets: booth?.assets ?? null, status };
}
