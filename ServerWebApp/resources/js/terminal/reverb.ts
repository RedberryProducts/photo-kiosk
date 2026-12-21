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

// The kiosk answers every ping, so this much silence means it has dropped off.
const KIOSK_SILENCE = 3 * PING_EVERY;

const encode = (bytes: Uint8Array) => btoa(String.fromCharCode(...bytes));
const decode = (text: string) => Uint8Array.from(atob(text), (char) => char.charCodeAt(0));

// Client events on the kiosk's own Reverb channel: the browser and the kiosk talk through Reverb,
// and this server only authorizes the subscription.
export function connectReverb(kioskId: number, handlers: Handlers): Transport {
    const name = `kiosk.${kioskId}`;
    const channel = echo().private(name);

    let ended = false;
    let answered = false;
    let heard = 0;
    let ping: ReturnType<typeof setInterval> | undefined;
    let waiting: ReturnType<typeof setTimeout> | undefined;

    // Laravel Cloud's Reverb drops client events with empty data, so ping and close carry the time they were sent.
    const sendPing = () => channel.whisper('shell.ping', { at: Date.now() });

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
            // Echo calls this again after it reconnects.
            if (ended) {
                return;
            }
            clearInterval(ping);
            clearTimeout(waiting);
            answered = false;

            handlers.onOpen();
            heard = Date.now();
            // Asked right away, because a shell that is busy with a quiet command prints nothing to go by.
            sendPing();
            ping = setInterval(() => {
                if (Date.now() - heard > KIOSK_SILENCE) {
                    handlers.onOutput(new TextEncoder().encode('\r\nKiosk stopped answering.\r\n'));
                    end();

                    return;
                }
                sendPing();
            }, PING_EVERY);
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
            heard = Date.now();
            handlers.onOutput(decode(event.d));
        })
        .listenForWhisper('shell.pong', () => {
            answered = true;
            heard = Date.now();
        })
        .listenForWhisper('shell.exit', end);

    return {
        // Once the session has ended nothing is sent: a resize would start a new shell nobody is watching.
        input: (bytes) => {
            if (ended) {
                return;
            }
            for (let at = 0; at < bytes.length; at += INPUT_CHUNK) {
                channel.whisper('shell.input', { d: encode(bytes.subarray(at, at + INPUT_CHUNK)) });
            }
        },
        resize: (cols, rows) => {
            if (!ended) {
                channel.whisper('shell.resize', { cols, rows });
            }
        },
        close: () => {
            // A session that already ended has no shell of its own left; closing would end someone else's.
            if (!ended) {
                channel.whisper('shell.close', { at: Date.now() });
            }
            ended = true;
            clearInterval(ping);
            clearTimeout(waiting);
            echo().leave(name);
        },
    };
}
