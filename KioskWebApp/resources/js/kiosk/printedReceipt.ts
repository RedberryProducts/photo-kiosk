import type { Receipt } from './devices';

// Until the booth has a real printer, the simulated one shows each receipt on /receipt/print instead.
export const PRINTED_RECEIPT_KEY = 'kiosk:printed-receipt';
export const PRINTED_RECEIPT_PATH = '/receipt/print';

export interface PrintedReceipt extends Receipt {
    number: number;
    printedAt: string;
}

let preview: Window | null = null;

export function readPrintedReceipt(): PrintedReceipt | null {
    try {
        const raw = localStorage.getItem(PRINTED_RECEIPT_KEY);
        return raw ? (JSON.parse(raw) as PrintedReceipt) : null;
    } catch {
        return null;
    }
}

export function showPrintedReceipt(receipt: Receipt) {
    const printed: PrintedReceipt = {
        ...receipt,
        number: (readPrintedReceipt()?.number ?? 0) + 1,
        printedAt: new Date().toISOString(),
    };
    localStorage.setItem(PRINTED_RECEIPT_KEY, JSON.stringify(printed));
    // An open preview tab updates itself from the storage event, so only open one when there is none.
    if (!preview || preview.closed) preview = window.open(PRINTED_RECEIPT_PATH, 'kiosk-receipt');
}
