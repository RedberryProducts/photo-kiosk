import type { RefObject } from 'react';

import type { CameraStatus } from '@/kiosk/useCamera';

interface Props {
    videoRef: RefObject<HTMLVideoElement | null>;
    status: CameraStatus;
}

export function CameraView({ videoRef, status }: Props) {
    const live = status === 'live';

    return (
        <div className="absolute inset-0 flex items-center justify-center bg-plate text-[15px] tracking-[0.1em] text-plate-text">
            <video
                ref={videoRef}
                className={`absolute inset-0 h-full w-full -scale-x-100 object-cover ${live ? '' : 'invisible'}`}
                playsInline
                muted
                autoPlay
            />
            {!live && <span>{status === 'unavailable' ? 'Camera unavailable' : 'Starting camera…'}</span>}
        </div>
    );
}
