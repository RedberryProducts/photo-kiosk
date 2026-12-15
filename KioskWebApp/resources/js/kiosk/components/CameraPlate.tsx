import type { ReactNode } from 'react';

import { PLATE_TAPES } from './shapes';
import { Tape } from './Tape';

const TAPES = [
    'top-[62px] left-[14px] rotate-[-32deg]',
    'top-[58px] left-[1150px] rotate-[30deg]',
    'top-[672px] left-[10px] rotate-[28deg]',
    'top-[676px] left-[1152px] rotate-[-26deg]',
];

export function CameraPlate({ shape, children }: { shape: string; children: ReactNode }) {
    return (
        <>
            <div className="absolute top-[62px] left-[30px] h-[640px] w-[1220px]" style={{ clipPath: shape }}>
                {children}
            </div>
            {TAPES.map((position, i) => (
                <Tape key={i} shape={PLATE_TAPES[i]} className={`h-[30px] w-[120px] ${position}`} />
            ))}
        </>
    );
}
