/** The alcohol sensor's own program on the kiosk. It answers with the latest ADC reading, `{"raw": 412, …}`, or 503 without one. */
export const BREATH = {
    url: 'http://127.0.0.1:8081/',
    everyMs: 250,
    timeoutMs: 1000,
    /** The reading climbs for a moment, so a blow counts by its highest value in this window. */
    peakMs: 1500,
    /** The resting level is the median reading over this long. It takes this long to learn after each run. */
    restMs: 3000,
    /** This many failed reads in a row mean the sensor is gone, and the booth asks less often until it's back. */
    failures: 4,
    retryMs: 5000,
} as const;

/** How far a peak rises above the resting level in bands 1 to 4 (Low, Medium, High, Very high). */
export const BAND_FLOORS = [400, 1200, 3000, 6000] as const;

export const bandFor = (rise: number) => BAND_FLOORS.filter((floor) => rise >= floor).length;

export function toReading(body: unknown): number {
    const raw = (body as { raw?: unknown } | null)?.raw;
    if (typeof raw !== 'number' || !Number.isFinite(raw)) throw new Error('The sensor sent no reading');
    return raw;
}

const median = (values: number[]) => values.toSorted((a, b) => a - b)[values.length >> 1];

/**
 * Turns a stream of readings into blows: returns the band once per blow, otherwise null.
 * The sensor never rests at 0, and its resting level drifts with heat and the alcohol in the room,
 * so a blow is a jump above the last few seconds, not above a fixed number.
 */
export function blowDetector() {
    let recent: { reading: number; at: number }[] = [];
    let watchingSince: number | null = null;
    let blow: { since: number; rest: number; peak: number } | null = null;

    const forget = () => {
        recent = [];
        watchingSince = null;
        blow = null;
    };

    return (reading: number, now: number, idle: boolean): number | null => {
        if (!idle) {
            forget();
            return null;
        }
        if (blow) {
            if (now - blow.since <= BREATH.peakMs) blow.peak = Math.max(blow.peak, reading);
            if (now - blow.since < BREATH.peakMs) return null;
            const band = bandFor(blow.peak - blow.rest);
            forget();
            return band;
        }
        watchingSince ??= now;
        recent = recent.filter(({ at }) => now - at <= BREATH.restMs);
        if (recent.length > 0 && now - watchingSince >= BREATH.restMs) {
            const rest = median(recent.map((past) => past.reading));
            // Right after a blow the level is still high and jumps around more, so it takes a bigger rise.
            if (reading - rest >= Math.max(BAND_FLOORS[0], rest / 2)) {
                blow = { since: now, rest, peak: reading };
                return null;
            }
        }
        recent.push({ reading, at: now });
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
