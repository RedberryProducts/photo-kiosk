import '@xterm/xterm/css/xterm.css';
import { useEffect, useRef, useState } from 'react';

import { connectReverb } from './reverb';

interface Props {
    kiosk: { id: number; name: string };
    onClose: () => void;
}

type Status = 'connecting' | 'open' | 'closed';

const statusLabel: Record<Status, string> = {
    connecting: 'Connecting',
    open: 'Connected',
    closed: 'Disconnected',
};

// A drawer with an interactive shell on one kiosk. Mounting it starts the session; unmounting ends it.
export function Session({ kiosk, onClose }: Props) {
    const box = useRef<HTMLDivElement>(null);
    const [status, setStatus] = useState<Status>('connecting');
    const [attempt, setAttempt] = useState(0);

    useEffect(() => {
        let disposed = false;
        let cleanup = () => {};

        void (async () => {
            // Loaded here because xterm.js needs the browser and this page may be server-rendered.
            const [{ Terminal: XTerm }, { FitAddon }] = await Promise.all([
                import('@xterm/xterm'),
                import('@xterm/addon-fit'),
            ]);
            if (disposed || !box.current) {
                return;
            }

            const term = new XTerm({
                cursorBlink: true,
                fontSize: 14,
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
                theme: { background: '#0b0d10' },
            });
            const fit = new FitAddon();
            term.loadAddon(fit);
            term.open(box.current);
            fit.fit();

            const transport = connectReverb(kiosk.id, {
                onOpen: () => {
                    setStatus('open');
                    transport.resize(term.cols, term.rows);
                    term.focus();
                },
                onOutput: (bytes) => term.write(bytes),
                onClose: () => {
                    setStatus('closed');
                    term.write('\r\n\x1b[90m[session ended]\x1b[0m\r\n');
                },
            });

            const encoder = new TextEncoder();
            const typed = term.onData((text) => transport.input(encoder.encode(text)));
            const resized = term.onResize(({ cols, rows }) => transport.resize(cols, rows));
            const observer = new ResizeObserver(() => fit.fit());
            observer.observe(box.current);

            cleanup = () => {
                observer.disconnect();
                typed.dispose();
                resized.dispose();
                transport.close();
                term.dispose();
            };
        })();

        return () => {
            disposed = true;
            cleanup();
        };
    }, [kiosk.id, attempt]);

    return (
        <section
            aria-label="Terminal"
            className="fixed inset-x-0 bottom-0 flex h-[60vh] translate-y-0 flex-col border-t border-white/10 bg-[#0b0d10] text-zinc-200 shadow-[0_-12px_40px_rgba(0,0,0,0.35)] transition-transform duration-300 ease-out starting:translate-y-full motion-reduce:transition-none"
        >
            <header className="flex items-center gap-3 border-b border-white/10 px-4 py-2 font-mono text-sm">
                <span className="font-medium">{kiosk.name}</span>
                <span
                    className={
                        status === 'open' ? 'text-emerald-400' : status === 'closed' ? 'text-red-400' : 'text-amber-300'
                    }
                >
                    {statusLabel[status]}
                </span>
                <span className="ml-auto" />
                {status === 'closed' && (
                    <button
                        type="button"
                        className="rounded border border-white/20 px-2 py-0.5 hover:bg-white/10"
                        onClick={() => {
                            setStatus('connecting');
                            setAttempt((n) => n + 1);
                        }}
                    >
                        Reconnect
                    </button>
                )}
                {/* Closing ends the session; Escape is left alone because vim needs it. */}
                <button
                    type="button"
                    aria-label="Close terminal"
                    className="rounded px-2 py-0.5 text-zinc-400 hover:bg-white/10 hover:text-zinc-100"
                    onClick={onClose}
                >
                    ✕
                </button>
            </header>

            <div ref={box} className="min-h-0 flex-1 p-2" />
        </section>
    );
}
