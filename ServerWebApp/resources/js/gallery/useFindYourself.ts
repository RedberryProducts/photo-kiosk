import { useCallback, useEffect, useRef, useState } from 'react';

import type { FindYourselfLinks, FoundPhoto } from './types';

const POLL_MS = 1500;
const GIVE_UP_MS = 30_000;

export type FindState =
    | { status: 'idle' }
    | { status: 'loading' | 'searching' }
    | { status: 'found'; photos: FoundPhoto[] }
    | { status: 'none' | 'noFace' | 'notFound' | 'failed' | 'busy' | 'invalid' };

/** What the person picked: a face from this visit, or their selfie. */
export type FindChoice = { kind: 'person'; guestId: number } | { kind: 'selfie' } | null;

type SearchAnswer = { status: 'pending' | 'found' | 'not_found' | 'no_face' | 'failed'; photos: FoundPhoto[] };

class SearchError extends Error {
    constructor(readonly state: FindState) {
        super(state.status);
    }
}

export function useFindYourself(links: FindYourselfLinks) {
    const [choice, setChoice] = useState<FindChoice>(null);
    const [state, setState] = useState<FindState>({ status: 'idle' });
    const current = useRef<AbortController | null>(null);

    useEffect(() => () => current.current?.abort(), []);

    const begin = useCallback((next: FindChoice, status: 'loading' | 'searching') => {
        current.current?.abort();
        const controller = new AbortController();
        current.current = controller;
        setChoice(next);
        setState({ status });

        return controller.signal;
    }, []);

    const finish = useCallback((signal: AbortSignal, work: Promise<FindState>) => {
        work.then(
            (next) => !signal.aborted && setState(next),
            (error: unknown) => {
                if (signal.aborted) {
                    return;
                }
                setState(error instanceof SearchError ? error.state : { status: 'failed' });
            },
        );
    }, []);

    const pickPerson = (guestId: number) => {
        const signal = begin({ kind: 'person', guestId }, 'loading');
        finish(
            signal,
            getJSON<{ photos: FoundPhoto[] }>(`${links.guestsUrl}/${guestId}/photos`, signal).then(({ photos }) =>
                photos.length > 0 ? { status: 'found', photos } : { status: 'none' },
            ),
        );
    };

    const searchSelfie = (selfie: File) => {
        const signal = begin({ kind: 'selfie' }, 'searching');
        finish(signal, findWithSelfie(links.selfieUrl, selfie, signal));
    };

    return { choice, state, pickPerson, searchSelfie };
}

async function findWithSelfie(url: string, selfie: File, signal: AbortSignal): Promise<FindState> {
    const body = new FormData();
    body.append('selfie', selfie);
    const response = await fetch(url, { method: 'POST', body, headers: requestHeaders(), signal });
    if (response.status === 422) {
        throw new SearchError({ status: 'invalid' });
    }
    if (response.status === 429) {
        throw new SearchError({ status: 'busy' });
    }
    if (!response.ok) {
        throw new SearchError({ status: 'failed' });
    }
    const { id } = (await response.json()) as { id: string };

    const giveUpAt = Date.now() + GIVE_UP_MS;
    while (Date.now() < giveUpAt) {
        await wait(POLL_MS, signal);
        const answer = await getJSON<SearchAnswer>(`${url}/${id}`, signal);
        switch (answer.status) {
            case 'pending':
                continue;
            case 'found':
                return answer.photos.length > 0 ? { status: 'found', photos: answer.photos } : { status: 'none' };
            case 'not_found':
                return { status: 'notFound' };
            case 'no_face':
                return { status: 'noFace' };
            default:
                return { status: 'failed' };
        }
    }

    return { status: 'failed' };
}

async function getJSON<T>(url: string, signal: AbortSignal): Promise<T> {
    const response = await fetch(url, { headers: requestHeaders(), signal });
    if (!response.ok) {
        throw new SearchError({ status: response.status === 429 ? 'busy' : 'failed' });
    }

    return (await response.json()) as T;
}

/** fetch doesn't send the CSRF cookie back by itself, so it goes in a header. */
function requestHeaders(): HeadersInit {
    const token = document.cookie
        .split('; ')
        .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);

    return { Accept: 'application/json', ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}) };
}

function wait(ms: number, signal: AbortSignal) {
    return new Promise<void>((resolve, reject) => {
        const timer = setTimeout(resolve, ms);
        signal.addEventListener(
            'abort',
            () => {
                clearTimeout(timer);
                reject(signal.reason);
            },
            { once: true },
        );
    });
}
