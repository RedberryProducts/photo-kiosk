import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { PanelButton } from '@/components/kiosk/PanelButton';
import { PanelSection } from '@/components/kiosk/PanelSection';
import { DamageReceipt, type ReceiptDetails } from '@/components/receipt/DamageReceipt';
import { FALLBACKS } from '@/kiosk/content';

const randomScores = (): [number, number] => [5 + Math.floor(Math.random() * 11), 10 + Math.floor(Math.random() * 36)];

export default function ReceiptPreview() {
    const [sample, setSample] = useState(0);
    const [scores, setScores] = useState<[number, number]>([7, 30]);
    const [thermal, setThermal] = useState(false);

    const details: ReceiptDetails = {
        packet: FALLBACKS[sample],
        scores,
        url: 'https://photokiosk.example/gallery/demo-0257',
        venue: 'Zeche',
        number: 257,
        date: new Date(2026, 11, 24),
    };

    return (
        <>
            <Head title="Receipt preview" />
            <main className="flex min-h-screen gap-10 bg-[#1b1b18] p-10 text-[#f3f1e6]">
                <aside className="sticky top-10 flex w-64 shrink-0 flex-col gap-5 self-start">
                    <PanelSection title={`Sample ${sample + 1} of ${FALLBACKS.length}`}>
                        <PanelButton onClick={() => setSample((sample + FALLBACKS.length - 1) % FALLBACKS.length)}>
                            Previous
                        </PanelButton>
                        <PanelButton onClick={() => setSample((sample + 1) % FALLBACKS.length)}>Next</PanelButton>
                    </PanelSection>
                    <PanelSection title={`Scores ${scores[0]}% + ${scores[1]}%`}>
                        <PanelButton onClick={() => setScores(randomScores())}>Random scores</PanelButton>
                    </PanelSection>
                    <PanelSection title="Paper">
                        <PanelButton pressed={thermal} onClick={() => setThermal(!thermal)}>
                            Thermal (black and white)
                        </PanelButton>
                    </PanelSection>
                </aside>
                <div
                    className="self-start shadow-2xl"
                    style={thermal ? { filter: 'grayscale(1) contrast(1.4)' } : undefined}
                >
                    <DamageReceipt details={details} />
                </div>
            </main>
        </>
    );
}
