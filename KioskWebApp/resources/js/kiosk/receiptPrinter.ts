import { toBlob } from 'html-to-image';
import { createElement } from 'react';
import { flushSync } from 'react-dom';
import { createRoot } from 'react-dom/client';

import { DamageReceipt, RECEIPT_WIDTH } from '@/components/receipt/DamageReceipt';

import type { Receipt } from './devices';
import { responseFailure } from './failure';

// Placeholder until the kiosk knows which event it serves.
const VENUE = 'Zeche';
const NUMBER_KEY = 'kiosk:receipt-number';

function nextNumber() {
    const number = (Number(localStorage.getItem(NUMBER_KEY)) || 0) + 1;
    localStorage.setItem(NUMBER_KEY, String(number));
    return number;
}

async function loaded(node: HTMLElement) {
    await document.fonts.ready;
    await Promise.all([...node.querySelectorAll('img')].map((img) => img.decode().catch(() => {})));
}

// html-to-image needs the receipt in the DOM, so it is drawn off-screen and removed after.
async function render(receipt: Receipt): Promise<Blob> {
    const host = document.createElement('div');
    host.style.cssText = 'position:fixed;left:-10000px;top:0;pointer-events:none';
    document.body.append(host);
    const root = createRoot(host);
    try {
        const details = { ...receipt, venue: VENUE, number: receipt.number ?? nextNumber(), date: new Date() };
        flushSync(() => root.render(createElement(DamageReceipt, { details })));
        const node = host.firstElementChild as HTMLElement;
        await loaded(node);
        // One CSS pixel is one printer dot, so the image must not be scaled up on high-density screens.
        const image = await toBlob(node, { pixelRatio: 1, width: RECEIPT_WIDTH, backgroundColor: '#ffffff' });
        if (!image) throw new Error('The receipt could not be drawn.');
        return image;
    } finally {
        root.unmount();
        host.remove();
    }
}

// The signal ends when the booth stops waiting for the printer, so a slow job is dropped instead of printing
// later, during the next guest's session.
export async function printReceipt(receipt: Receipt, signal: AbortSignal): Promise<void> {
    const image = await render(receipt);
    signal.throwIfAborted();
    const form = new FormData();
    form.append('receipt', image, 'receipt.png');
    const response = await fetch('/api/printed-receipts', {
        method: 'POST',
        headers: { Accept: 'application/json' },
        body: form,
        signal,
    });
    if (!response.ok) throw await responseFailure(response, 'Printing');
}
