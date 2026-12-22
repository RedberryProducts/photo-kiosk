const pad = (value: number) => String(value).padStart(2, '0');

export function reportDate(capturedAt: string | null): string | null {
    if (!capturedAt) {
        return null;
    }
    const when = new Date(capturedAt);

    return `${pad(when.getDate())}.${pad(when.getMonth() + 1)}.${when.getFullYear()}`;
}

export function reportTime(capturedAt: string | null): string | null {
    if (!capturedAt) {
        return null;
    }
    const when = new Date(capturedAt);

    return `${pad(when.getHours())}:${pad(when.getMinutes())}`;
}
