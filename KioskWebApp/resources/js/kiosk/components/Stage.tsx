import { useLayoutEffect, useState, type ReactNode } from 'react';

const WIDTH = 1280;
const HEIGHT = 1024;

function fitScale() {
    return Math.min(window.innerWidth / WIDTH, window.innerHeight / HEIGHT);
}

export function Stage({ children }: { children: ReactNode }) {
    const [scale, setScale] = useState(1);

    useLayoutEffect(() => {
        const onResize = () => setScale(fitScale());
        onResize();
        window.addEventListener('resize', onResize);

        return () => window.removeEventListener('resize', onResize);
    }, []);

    return (
        <div className="fixed inset-0 flex items-center justify-center overflow-hidden bg-black">
            <div
                className="relative h-[1024px] w-[1280px] shrink-0 overflow-hidden"
                style={{ transform: `scale(${scale})` }}
            >
                {children}
            </div>
        </div>
    );
}
