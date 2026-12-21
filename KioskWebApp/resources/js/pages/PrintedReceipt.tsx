import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { DamageReceipt } from '@/components/receipt/DamageReceipt';
import { type PrintedReceipt as Printed, PRINTED_RECEIPT_KEY, readPrintedReceipt } from '@/kiosk/printedReceipt';

// Placeholder until the kiosk knows which event it serves.
const VENUE = 'Zeche';

export default function PrintedReceipt() {
    const [printed, setPrinted] = useState<Printed | null>(null);

    useEffect(() => {
        setPrinted(readPrintedReceipt());
        const onStorage = (event: StorageEvent) => {
            if (event.key === PRINTED_RECEIPT_KEY) setPrinted(readPrintedReceipt());
        };
        window.addEventListener('storage', onStorage);
        return () => window.removeEventListener('storage', onStorage);
    }, []);

    return (
        <>
            <Head title="Printed receipt" />
            <main className="flex min-h-screen justify-center bg-white">
                {printed ? (
                    <DamageReceipt details={{ ...printed, venue: VENUE, date: new Date(printed.printedAt) }} />
                ) : (
                    <p className="mt-24 text-sm text-neutral-500">
                        No receipt yet. Finish a booth session and it shows up here.
                    </p>
                )}
            </main>
        </>
    );
}
