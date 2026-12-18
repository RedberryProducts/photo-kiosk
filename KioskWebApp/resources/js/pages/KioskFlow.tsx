import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { BoothMessage } from '@/components/kiosk/BoothMessage';
import { ClickBursts } from '@/components/kiosk/ClickBursts';
import { KeyHint } from '@/components/kiosk/KeyHint';
import { PanelButton } from '@/components/kiosk/PanelButton';
import { PanelSection } from '@/components/kiosk/PanelSection';
import { SessionStatus } from '@/components/kiosk/SessionStatus';
import { StageTrack } from '@/components/kiosk/StageTrack';
import { ToggleList } from '@/components/kiosk/ToggleList';
import { useAutoReplay } from '@/hooks/useAutoReplay';
import { useFlowControls } from '@/hooks/useFlowControls';
import { useKioskEngine } from '@/hooks/useKioskEngine';
import { useKioskKeys } from '@/hooks/useKioskKeys';
import { useKioskMoment } from '@/hooks/useKioskMoment';
import { useSimulation } from '@/hooks/useSimulation';
import { useStageTap } from '@/hooks/useStageTap';
import { NORMAL_SIMULATION, randomSensorBand, readKioskQuery, SCENARIOS, SENSOR_BANDS } from '@/kiosk/simulation';
import { describeMoment, sessionProgress, sessionTimeOf, stageIndexOf } from '@/kiosk/timeline';

export default function KioskFlow() {
    const [query] = useState(() => readKioskQuery(typeof location === 'undefined' ? '' : location.search));
    const controls = useSimulation(NORMAL_SIMULATION);
    const { canvasRef, containerRef, engine, assets, status } = useKioskEngine({
        simulation: controls.simulation,
        tracking: controls.tracking,
        liveCamera: query.liveCamera,
        developer: query.developer,
        fitTo: 'container',
    });
    const moment = useKioskMoment(engine);
    const { startRun, runScenario, toggles, autoReplay } = useFlowControls(engine, assets, controls);
    const onPointerDown = useStageTap(engine);
    useKioskKeys(engine);
    useAutoReplay(engine, autoReplay, moment.screen);

    return (
        <>
            <Head title="Kiosk flow" />
            <div className="grid min-h-dvh gap-4 bg-[#080808] p-4 font-[Sora] text-sm font-medium text-[#F8E655] lg:h-dvh lg:grid-cols-[minmax(0,1fr)_300px]">
                <main className="flex min-h-0 min-w-0 flex-col gap-3">
                    <header className="flex flex-wrap items-baseline justify-between gap-3 border-b-2 border-[#F8E655] pb-2.5">
                        <h1 className="text-[15px] font-bold tracking-wider uppercase">Wrecking Ball · kiosk flow</h1>
                        <small className="text-xs text-[#c7c6b8]">
                            Zeche / 24.12.2026 · {query.liveCamera ? 'live camera' : 'sample photos'} and simulated
                            hardware
                        </small>
                    </header>
                    <div
                        ref={containerRef}
                        className="relative flex aspect-[3/2] items-center justify-center bg-black lg:aspect-auto lg:min-h-0 lg:flex-1"
                    >
                        <canvas
                            ref={canvasRef}
                            onPointerDown={onPointerDown}
                            aria-label="Kiosk screen"
                            className="block cursor-pointer touch-none"
                        />
                        <BoothMessage status={status} className="absolute font-bold" />
                    </div>
                    <SessionStatus
                        label={engine ? describeMoment(moment) : 'Loading'}
                        time={sessionTimeOf(moment)}
                        progress={sessionProgress(moment)}
                    />
                    <StageTrack active={stageIndexOf(moment)} />
                </main>
                <aside className="flex flex-col gap-3.5 overflow-auto lg:border-l lg:border-[#3d391b] lg:pl-4">
                    <PanelButton primary onClick={() => startRun(randomSensorBand())}>
                        Play the whole flow
                    </PanelButton>
                    <PanelSection title="Blow into the sensor">
                        {SENSOR_BANDS.map((label, band) => (
                            <PanelButton key={label} onClick={() => startRun(band)}>
                                {label}
                            </PanelButton>
                        ))}
                        <PanelButton onClick={() => startRun(null)}>Tap</PanelButton>
                    </PanelSection>
                    <PanelSection title="Try a scenario">
                        {SCENARIOS.map(([id, label]) => (
                            <PanelButton key={id} onClick={() => runScenario(id)}>
                                {label}
                            </PanelButton>
                        ))}
                    </PanelSection>
                    <PanelSection title="Booth state">
                        <ToggleList toggles={toggles} />
                    </PanelSection>
                    <PanelSection title="Staff">
                        <PanelButton disabled={!engine?.canDiscard()} onClick={() => engine?.discard()}>
                            Discard
                        </PanelButton>
                        <PanelButton
                            pressed={moment.screen === 'service'}
                            onClick={() => engine?.setService(moment.screen !== 'service')}
                        >
                            Service mode
                        </PanelButton>
                    </PanelSection>
                    <PanelSection title="Keys">
                        <p className="text-xs text-[#c7c6b8]">
                            <KeyHint>0</KeyHint>–<KeyHint>4</KeyHint> blow at a sensor band · <KeyHint>Space</KeyHint>{' '}
                            tap · <KeyHint>Esc</KeyHint> discard. Click the screen to tap it.
                        </p>
                    </PanelSection>
                </aside>
            </div>
            <ClickBursts />
        </>
    );
}
