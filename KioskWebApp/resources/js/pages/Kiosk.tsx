import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { useAutoReplay } from '@/hooks/useAutoReplay';
import { BlockedScreen } from '@/components/kiosk/BlockedScreen';
import { BoothMessage } from '@/components/kiosk/BoothMessage';
import { ClickBursts } from '@/components/kiosk/ClickBursts';
import { PanelButton } from '@/components/kiosk/PanelButton';
import { ToggleList } from '@/components/kiosk/ToggleList';
import { useDeveloperHandle } from '@/hooks/useDeveloperHandle';
import { useFlowControls } from '@/hooks/useFlowControls';
import { useKioskActivation } from '@/hooks/useKioskActivation';
import { useKioskEngine } from '@/hooks/useKioskEngine';
import { useKioskKeys } from '@/hooks/useKioskKeys';
import { useKioskMoment } from '@/hooks/useKioskMoment';
import { useSimulation } from '@/hooks/useSimulation';
import { useStageTap } from '@/hooks/useStageTap';
import { useToggleKey } from '@/hooks/useToggleKey';
import type { KioskSetup } from '@/kiosk/setup';
import { isBlocked } from '@/kiosk/setup';
import { readKioskQuery, SENSOR_BANDS } from '@/kiosk/simulation';

const PANEL_KEY = 'd';

export default function Kiosk({ setup }: { setup: KioskSetup }) {
    useKioskActivation(setup);

    if (isBlocked(setup)) {
        return (
            <>
                <Head title="Wrecking Ball" />
                <BlockedScreen setup={setup} />
            </>
        );
    }

    return <Booth />;
}

function Booth() {
    const [query] = useState(() => readKioskQuery(typeof location === 'undefined' ? '' : location.search));
    const controls = useSimulation(query.simulation);
    const { canvasRef, engine, assets, status } = useKioskEngine({
        simulation: controls.simulation,
        tracking: controls.tracking,
        liveCamera: query.liveCamera,
        developer: query.developer,
        fitTo: 'window',
    });
    const { screen } = useKioskMoment(engine);
    const { startRun, toggles, autoReplay } = useFlowControls(engine, assets, controls);
    const panelOpen = useToggleKey(PANEL_KEY, query.developer);
    const onPointerDown = useStageTap(engine);
    useKioskKeys(engine);
    useDeveloperHandle(engine, query.developer);
    useAutoReplay(engine, autoReplay, screen);

    return (
        <>
            <Head title="Wrecking Ball" />
            <div className="fixed inset-0 flex cursor-none items-center justify-center overflow-hidden bg-black select-none">
                <canvas
                    ref={canvasRef}
                    onPointerDown={onPointerDown}
                    aria-label="Wrecking Ball photo booth"
                    className="block touch-none"
                />
                <BoothMessage status={status} className="absolute font-[Sora] text-lg font-bold text-[#F8E655]" />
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
