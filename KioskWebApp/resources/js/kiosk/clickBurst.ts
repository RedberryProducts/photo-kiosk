export const BURST_DURATION_MS = 650;

const SHARD_COUNT = 7;
const SHARD_SPREAD_DEGREES = 360 / SHARD_COUNT;

export interface Shard {
    angle: number;
    distance: number;
    spin: number;
    size: number;
}

export interface Burst {
    id: number;
    x: number;
    y: number;
    tilt: number;
    shards: Shard[];
}

const between = (low: number, high: number) => low + Math.random() * (high - low);

export function createBurst(id: number, x: number, y: number): Burst {
    return {
        id,
        x,
        y,
        tilt: between(-25, 25),
        shards: Array.from({ length: SHARD_COUNT }, (_, index) => ({
            angle: index * SHARD_SPREAD_DEGREES + between(-18, 18),
            distance: between(46, 92),
            spin: between(-320, 320),
            size: between(10, 18),
        })),
    };
}
