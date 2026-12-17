import { useClickBursts } from '@/hooks/useClickBursts';
import { BURST_DURATION_MS } from '@/kiosk/clickBurst';

export function ClickBursts() {
    const bursts = useClickBursts();
    return (
        <div aria-hidden className="pointer-events-none fixed inset-0 z-50 overflow-hidden">
            {bursts.map(({ id, x, y, tilt, shards }) => (
                <div
                    key={id}
                    className="click-burst absolute"
                    style={
                        {
                            left: x,
                            top: y,
                            '--burst-ms': `${BURST_DURATION_MS}ms`,
                            '--burst-tilt': `${tilt}deg`,
                        } as React.CSSProperties
                    }
                >
                    <span className="click-burst-ring" />
                    <img className="click-burst-pop" src="/wb/fx/pop.svg" alt="" />
                    {shards.map(({ angle, distance, spin, size }) => (
                        <img
                            key={angle}
                            className="click-burst-shard"
                            src="/wb/fx/flake.svg"
                            alt=""
                            style={
                                {
                                    width: size,
                                    '--shard-angle': `${angle}deg`,
                                    '--shard-distance': `${distance}px`,
                                    '--shard-spin': `${spin}deg`,
                                } as React.CSSProperties
                            }
                        />
                    ))}
                </div>
            ))}
        </div>
    );
}
