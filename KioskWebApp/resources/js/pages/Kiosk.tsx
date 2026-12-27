import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { useAutoReplay } from '@/hooks/useAutoReplay';
import { useBreathSensor } from '@/hooks/useBreathSensor';
import { BoothMessage } from '@/components/kiosk/BoothMessage';
import { FailureDetail } from '@/components/kiosk/FailureDetail';
import { ClickBursts } from '@/components/kiosk/ClickBursts';
import { PanelButton } from '@/components/kiosk/PanelButton';
import { ToggleList } from '@/components/kiosk/ToggleList';
import { useDeveloperHandle } from '@/hooks/useDeveloperHandle';
import { useFlowControls } from '@/hooks/useFlowControls';
import { useKioskEngine } from '@/hooks/useKioskEngine';
import { useKioskKeys } from '@/hooks/useKioskKeys';
import { useKioskMoment } from '@/hooks/useKioskMoment';
import { useSimulation } from '@/hooks/useSimulation';
import { useStageTap } from '@/hooks/useStageTap';
import { useToggleKey } from '@/hooks/useToggleKey';
import { type KioskQuery, readKioskQuery, SENSOR_BANDS } from '@/kiosk/simulation';
import { showsFailure } from '@/kiosk/failure';

const PANEL_KEY = 'd';

export default function Kiosk() {
    const [query] = useState(() => readKioskQuery(typeof location === 'undefined' ? '' : location.search));
    const [assigned, setAssigned] = useState<boolean | null>(null);

    useEffect(() => {
        if (!query.liveGallery) return;
        const stream = new EventSource('/api/assignment');
        stream.addEventListener('assignment', (event) => setAssigned(event.data === 'true'));
        return () => stream.close();
    }, [query.liveGallery]);

    if (query.liveGallery && !assigned) {
        return (
            <main
                role="status"
                className="fixed inset-0 grid cursor-none place-items-center bg-black font-[Sora] text-4xl font-bold text-[#F8E655]"
            >
                <Head title="Wrecking Ball" />
                {assigned === null ? 'Checking event…' : 'No event assigned'}
            </main>
        );
    }

    return <Booth query={query} />;
}

function Booth({ query }: { query: KioskQuery }) {
    const controls = useSimulation(query.simulation);
    const { canvasRef, containerRef, engine, assets, status } = useKioskEngine({
        simulation: controls.simulation,
        tracking: controls.tracking,
        liveCamera: query.liveCamera,
        dslrCamera: query.dslrCamera,
        freezingCamera: query.freezingCamera,
        liveGallery: query.liveGallery,
        livePrinter: query.livePrinter,
        developer: query.developer,
    });
    const { screen } = useKioskMoment(engine);
    const { startRun, toggles, autoReplay } = useFlowControls(engine, assets, controls);
    const panelOpen = useToggleKey(PANEL_KEY, query.developer);
    const onPointerDown = useStageTap(engine);
    useKioskKeys(engine);
    useBreathSensor(engine, query.liveSensor, controls);
    useDeveloperHandle(engine, query.developer);
    useAutoReplay(engine, autoReplay, screen);

    return (
        <>
            <Head title="Wrecking Ball" />
            <div
                ref={containerRef}
                className="fixed inset-0 flex cursor-none items-center justify-center overflow-hidden bg-black select-none"
            >
                <canvas
                    ref={canvasRef}
                    onPointerDown={onPointerDown}
                    aria-label="Wrecking Ball photo booth"
                    className="block touch-none"
                />
                <BoothMessage status={status} className="absolute font-[Sora] text-lg font-bold text-[#F8E655]" />
                <FailureDetail text={engine && showsFailure(screen) ? engine.failure : null} />
                {panelOpen && engine && (
                    <aside className="absolute bottom-3 left-3 flex max-w-[95vw] cursor-auto flex-wrap items-center gap-2 border border-[#736b31] bg-black/85 p-2 font-[Sora] text-[#F8E655]">
                        <span className="px-1 text-xs font-bold">{screen}</span>
                        {SENSOR_BANDS.map((label, band) => (
                            <PanelButton key={label} onClick={() => startRun(band)}>
                                {label}
                            </PanelButton>
                        ))}
                        <PanelButton onClick={() => startRun(null)}>Tap</PanelButton>
                        <ToggleList toggles={toggles} />
                        <PanelButton
                            pressed={screen === 'service'}
                            onClick={() => engine.setService(screen !== 'service')}
                        >
                            Service
                        </PanelButton>
                    </aside>
                )}
            </div>
            <ClickBursts />
        </>
    );
}
