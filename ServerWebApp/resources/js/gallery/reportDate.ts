// The booth's time, like the cards and the hour filter, whatever time zone the phone is in.
const tbilisi = new Intl.DateTimeFormat('en-GB', {
    timeZone: 'Asia/Tbilisi',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
});

function parts(capturedAt: string): Record<string, string> {
    return Object.fromEntries(tbilisi.formatToParts(new Date(capturedAt)).map((part) => [part.type, part.value]));
}

export function reportDate(capturedAt: string | null): string | null {
    if (!capturedAt) {
        return null;
    }
    const { day, month, year } = parts(capturedAt);

    return `${day}.${month}.${year}`;
}

export function reportTime(capturedAt: string | null): string | null {
    if (!capturedAt) {
        return null;
    }
    const { hour, minute } = parts(capturedAt);

    return `${hour}:${minute}`;
}
