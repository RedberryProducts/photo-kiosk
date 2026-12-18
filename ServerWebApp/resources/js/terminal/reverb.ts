import { echo } from '@laravel/echo-react';

export interface Handlers {
    onOpen: () => void;
    onOutput: (bytes: Uint8Array) => void;
    onClose: () => void;
}

export interface Transport {
    input: (bytes: Uint8Array) => void;
    // The first resize after onOpen starts the shell at that size.
    resize: (cols: number, rows: number) => void;
    close: () => void;
}

// Reverb refuses messages over 10,000 bytes, and base64 makes the bytes a third larger.
const INPUT_CHUNK = 4000;

// A closed tab cannot say goodbye, so the kiosk ends the shell when these stop arriving.
const PING_EVERY = 5000;

// How long the kiosk gets to answer before the page says it is not there.
const ANSWER_WITHIN = 4000;

const encode = (bytes: Uint8Array) => btoa(String.fromCharCode(...bytes));
const decode = (text: string) => Uint8Array.from(atob(text), (char) => char.charCodeAt(0));

// Client events on the kiosk's own Reverb channel: the browser and the kiosk talk through Reverb,
// and this server only authorizes the subscription.
export function connectReverb(kioskId: number, handlers: Handlers): Transport {
    const name = `kiosk.${kioskId}`;
    const channel = echo().private(name);

    let ended = false;
    let answered = false;
    let ping: ReturnType<typeof setInterval> | undefined;
    let waiting: ReturnType<typeof setTimeout> | undefined;

    const end = () => {
        if (ended) {
            return;
        }
        ended = true;
        clearInterval(ping);
        clearTimeout(waiting);
        handlers.onClose();
    };

    channel
        .subscribed(() => {
            handlers.onOpen();
            ping = setInterval(() => channel.whisper('shell.ping', {}), PING_EVERY);
            waiting = setTimeout(() => {
                if (!answered) {
                    handlers.onOutput(new TextEncoder().encode('Kiosk is not connected.\r\n'));
                    end();
                }
            }, ANSWER_WITHIN);
        })
        .error(end)
        .listenForWhisper('shell.output', (event: { d: string }) => {
            answered = true;
            handlers.onOutput(decode(event.d));
        })
        .listenForWhisper('shell.exit', end);

    return {
        input: (bytes) => {
            for (let at = 0; at < bytes.length; at += INPUT_CHUNK) {
                channel.whisper('shell.input', { d: encode(bytes.subarray(at, at + INPUT_CHUNK)) });
            }
        },
        resize: (cols, rows) => channel.whisper('shell.resize', { cols, rows }),
        close: () => {
            ended = true;
            clearInterval(ping);
            clearTimeout(waiting);
            channel.whisper('shell.close', {});
            echo().leave(name);
        },
    };
}
