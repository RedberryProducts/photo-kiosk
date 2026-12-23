/** The alcohol sensor's own program on the kiosk. It answers with the latest ADC reading, `{"raw": 412, …}`, or 503 without one. */
export const BREATH = {
    url: 'http://127.0.0.1:8081/',
    everyMs: 250,
    timeoutMs: 1000,
    /** The reading climbs for a moment, so a blow counts by its highest value in this window. */
    peakMs: 1500,
    /** This many failed reads in a row mean the sensor is gone, and the booth asks less often until it's back. */
    failures: 4,
    retryMs: 5000,
} as const;

/** The lowest peak of bands 1 to 4 (Low, Medium, High, Very high). Below the first, nobody is blowing. */
export const BAND_FLOORS = [400, 1200, 3000, 6000] as const;

export const bandFor = (peak: number) => BAND_FLOORS.filter((floor) => peak >= floor).length;

export function toReading(body: unknown): number {
    const raw = (body as { raw?: unknown } | null)?.raw;
    if (typeof raw !== 'number' || !Number.isFinite(raw)) throw new Error('The sensor sent no reading');
    return raw;
}

/** Turns a stream of readings into blows: returns the band once per blow, otherwise null. */
export function blowDetector() {
    // Not ready until a calm reading, so one blow never counts twice and an old one never starts a run.
    let ready = false;
    let blow: { since: number; peak: number } | null = null;

    return (reading: number, now: number, idle: boolean): number | null => {
        if (!idle) {
            ready = false;
            blow = null;
            return null;
        }
        if (blow) {
            if (now - blow.since <= BREATH.peakMs) blow.peak = Math.max(blow.peak, reading);
            if (now - blow.since < BREATH.peakMs) return null;
            const band = bandFor(blow.peak);
            ready = false;
            blow = null;
            return band;
        }
        if (bandFor(reading) === 0) ready = true;
        else if (ready) blow = { since: now, peak: reading };
        return null;
    };
}

interface BreathWatcher {
    idle: () => boolean;
    onBlow: (band: number) => void;
    onAvailable: (available: boolean) => void;
}

/** Reads the sensor until the returned function is called. */
export function watchBreath({ idle, onBlow, onAvailable }: BreathWatcher): () => void {
    const stop = new AbortController();
    let detect = blowDetector();
    let failures = 0;
    let timer: ReturnType<typeof setTimeout>;

    const read = async () => {
        try {
            const signal = AbortSignal.any([stop.signal, AbortSignal.timeout(BREATH.timeoutMs)]);
            const response = await fetch(BREATH.url, { cache: 'no-store', signal });
            if (!response.ok) throw new Error(`The sensor answered ${response.status}`);
            const reading = toReading(await response.json());
            if (stop.signal.aborted) return;
            failures = 0;
            onAvailable(true);
            const band = detect(reading, performance.now(), idle());
            if (band !== null) onBlow(band);
        } catch (error) {
            if (stop.signal.aborted) return;
            failures++;
            if (failures === BREATH.failures) {
                console.warn('The alcohol sensor is not answering.', error);
                detect = blowDetector();
                onAvailable(false);
            }
        }
        timer = setTimeout(read, failures < BREATH.failures ? BREATH.everyMs : BREATH.retryMs);
    };
    void read();

    return () => {
        stop.abort();
        clearTimeout(timer);
    };
}
