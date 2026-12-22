import { router } from '@inertiajs/react';
import { type FormEvent, useEffect, useRef, useState } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import { prepareSelfie, type SelfieIssue, searchSelfie } from '../../gallery/selfieSearch';
import { useObjectUrl } from '../../gallery/useObjectUrl';
import { Modal } from './GalleryDialogs';
import { Icon } from './Icon';

/** Where the finder starts: the search field, or the selfie search. */
export type FinderStart = 'search' | 'selfie';

type Source = 'camera' | 'file';

type Step =
    | { kind: 'search'; retry?: boolean }
    | { kind: 'interrupted' }
    | { kind: 'selfie' }
    | { kind: 'preview'; photo: Blob; source: Source }
    | { kind: 'searching'; photo: Blob; source: Source }
    | { kind: 'issue'; issue: SelfieIssue; photo?: Blob; source?: Source };

type Props = {
    /** Null while the finder is closed. */
    start: FinderStart | null;
    findUrl: string;
    /** Null while the event has face search off. */
    selfieUrl: string | null;
    initial: string;
    onClose: () => void;
};

const COPY = GALLERY_COPY.selfie;

/**
 * "Find my photos": a report number opens its visit, words from the roast list the visits that have them, and a
 * selfie lists the visits its face is in.
 */
export function Finder({ start, findUrl, selfieUrl, initial, onClose }: Props) {
    const [step, setStep] = useState<Step>({ kind: 'search' });
    // What the guest typed outlives a failed search and a detour to the selfie.
    const [typed, setTyped] = useState(initial);
    const camera = useRef<HTMLInputElement>(null);
    const device = useRef<HTMLInputElement>(null);
    const search = useRef<AbortController | null>(null);

    useEffect(() => {
        if (start) {
            setTyped(initial);
            setStep({ kind: start === 'selfie' && selfieUrl ? 'selfie' : 'search' });
        } else {
            search.current?.abort();
        }
        // oxlint-disable-next-line react-hooks/exhaustive-deps -- the typed text resets only when the finder opens
    }, [start, selfieUrl]);

    async function picked(file: File | undefined, source: Source) {
        if (!file) {
            return;
        }
        const photo = await prepareSelfie(file);
        setStep(photo ? { kind: 'preview', photo, source } : { kind: 'issue', issue: 'file', source });
    }

    async function find(photo: Blob, source: Source) {
        if (!selfieUrl) {
            return;
        }
        const controller = new AbortController();
        search.current = controller;
        setStep({ kind: 'searching', photo, source });
        try {
            const result = await searchSelfie(selfieUrl, photo, controller.signal);
            if ('found' in result) {
                onClose();
                router.visit(result.found);
            } else {
                setStep({ kind: 'issue', issue: result.issue, photo, source });
            }
        } catch {
            // Cancelled: the step already moved on.
        }
    }

    function cancel() {
        search.current?.abort();
        onClose();
    }

    function pick(source: Source) {
        (source === 'camera' ? camera : device).current?.click();
    }

    const title = {
        search: GALLERY_COPY.list.findPhotos,
        interrupted: GALLERY_COPY.finder.interrupted,
        selfie: COPY.title,
        preview: COPY.confirm,
        searching: COPY.searching,
        issue: step.kind === 'issue' ? COPY.issues[step.issue][0] : '',
    }[step.kind];

    return (
        <Modal open={start !== null} title={title} className="wb-finder" onClose={cancel}>
            {start !== null && step.kind === 'search' && (
                <FindForm
                    findUrl={findUrl}
                    value={typed}
                    retry={step.retry ?? false}
                    onChange={setTyped}
                    onFound={onClose}
                    onInterrupted={() => setStep({ kind: 'interrupted' })}
                    onSelfie={selfieUrl ? () => setStep({ kind: 'selfie' }) : null}
                />
            )}
            {step.kind === 'interrupted' && (
                <>
                    <p>{GALLERY_COPY.finder.interruptedHint}</p>
                    <button
                        type="button"
                        className="wb-primary"
                        onClick={() => setStep({ kind: 'search', retry: true })}
                    >
                        {GALLERY_COPY.finder.tryAgain}
                    </button>
                    <button type="button" className="wb-text" onClick={() => setStep({ kind: 'search' })}>
                        {GALLERY_COPY.finder.back}
                    </button>
                </>
            )}
            {step.kind === 'selfie' && (
                <>
                    <p>{COPY.intro}</p>
                    <button type="button" className="wb-primary" onClick={() => pick('camera')}>
                        <Icon name="camera" size={20} />
                        {COPY.take}
                    </button>
                    <button type="button" className="wb-secondary" onClick={() => pick('file')}>
                        <Icon name="share" />
                        {COPY.choose}
                    </button>
                    <button type="button" className="wb-text" onClick={() => setStep({ kind: 'search' })}>
                        {COPY.back}
                    </button>
                    <p className="wb-privacy">{COPY.privacy}</p>
                </>
            )}
            {step.kind === 'preview' && (
                <>
                    <SelfiePreview photo={step.photo} />
                    <button type="button" className="wb-primary" onClick={() => void find(step.photo, step.source)}>
                        {COPY.find}
                        <Icon name="next" />
                    </button>
                    <button type="button" className="wb-secondary" onClick={() => pick(step.source)}>
                        {step.source === 'camera' ? COPY.retake : COPY.chooseAnother}
                    </button>
                    <button type="button" className="wb-text" onClick={cancel}>
                        {COPY.cancel}
                    </button>
                </>
            )}
            {step.kind === 'searching' && (
                <>
                    <p>{COPY.checking}</p>
                    <div className="wb-loader wb-loading" role="progressbar" aria-label={COPY.progress} />
                    <button type="button" className="wb-secondary" onClick={cancel}>
                        {COPY.cancelSearch}
                    </button>
                </>
            )}
            {step.kind === 'issue' && (
                <>
                    <p>{COPY.issues[step.issue][1]}</p>
                    <button
                        type="button"
                        className="wb-primary"
                        onClick={() => {
                            if (step.issue === 'down') {
                                setStep({ kind: 'search' });
                            } else if ((step.issue === 'retry' || step.issue === 'busy') && step.photo) {
                                void find(step.photo, step.source ?? 'file');
                            } else {
                                setStep({ kind: 'selfie' });
                            }
                        }}
                    >
                        {COPY.issues[step.issue][2]}
                    </button>
                    {step.issue !== 'down' && (
                        <button type="button" className="wb-text" onClick={() => setStep({ kind: 'search' })}>
                            {COPY.back}
                        </button>
                    )}
                </>
            )}
            <input
                ref={camera}
                type="file"
                accept="image/*"
                capture="user"
                hidden
                onChange={(change) => {
                    void picked(change.target.files?.[0], 'camera');
                    change.target.value = '';
                }}
            />
            <input
                ref={device}
                type="file"
                accept="image/*"
                hidden
                onChange={(change) => {
                    void picked(change.target.files?.[0], 'file');
                    change.target.value = '';
                }}
            />
        </Modal>
    );
}

function SelfiePreview({ photo }: { photo: Blob }) {
    const url = useObjectUrl(photo);

    return url ? <img className="wb-self-pic" src={url} alt={COPY.preview} /> : null;
}

function FindForm({
    findUrl,
    value,
    retry,
    onChange,
    onFound,
    onInterrupted,
    onSelfie,
}: {
    findUrl: string;
    value: string;
    /** Searches what was typed at once, after "Try again". */
    retry: boolean;
    onChange: (value: string) => void;
    onFound: () => void;
    onInterrupted: () => void;
    onSelfie: (() => void) | null;
}) {
    const [warning, setWarning] = useState('');
    const [busy, setBusy] = useState(false);
    const request = useRef<AbortController | null>(null);
    const copy = GALLERY_COPY.finder;

    async function submit() {
        request.current?.abort();
        const controller = new AbortController();
        request.current = controller;
        setBusy(true);
        setWarning('');
        const result = await find(findUrl, value.trim(), controller.signal);
        if (controller.signal.aborted) {
            return;
        }
        setBusy(false);
        if ('url' in result) {
            onFound();
            router.visit(result.url);
        } else if ('message' in result) {
            setWarning(result.message);
        } else {
            onInterrupted();
        }
    }

    // Closing the finder cancels a search still on its way.
    useEffect(() => () => request.current?.abort(), []);

    useEffect(() => {
        if (retry) {
            void submit();
        }
        // oxlint-disable-next-line react-hooks/exhaustive-deps -- runs once, when the form comes back for a retry
    }, []);

    return (
        <>
            <form
                onSubmit={(event: FormEvent) => {
                    event.preventDefault();
                    void submit();
                }}
                aria-busy={busy}
            >
                <input
                    // oxlint-disable-next-line jsx-a11y/no-autofocus -- the dialog exists to type into this field
                    autoFocus
                    aria-label={copy.label}
                    maxLength={100}
                    placeholder={window.innerWidth < 465 ? copy.placeholderShort : copy.placeholder}
                    value={value}
                    onChange={(event) => {
                        onChange(event.target.value);
                        setWarning('');
                    }}
                />
                <div className="wb-warning" role="alert">
                    {warning}
                </div>
                <button type="submit" className="wb-primary" disabled={busy}>
                    <Icon name="find" />
                    {busy ? copy.searching : copy.submit}
                </button>
            </form>
            {onSelfie && (
                <button type="button" className="wb-secondary" onClick={onSelfie}>
                    <Icon name="camera" size={20} />
                    {copy.selfie}
                </button>
            )}
        </>
    );
}

type FindResult = { url: string } | { message: string } | { interrupted: true };

async function find(findUrl: string, q: string, signal: AbortSignal): Promise<FindResult> {
    try {
        const separator = findUrl.includes('?') ? '&' : '?';
        const response = await fetch(`${findUrl}${separator}${new URLSearchParams({ q })}`, {
            headers: { Accept: 'application/json' },
            signal,
        });
        if (response.status === 429) {
            return { message: GALLERY_COPY.finder.busy };
        }
        const body = (await response.json()) as { url?: string; message?: string };
        if (response.ok && body.url) {
            return { url: body.url };
        }
        if (response.status === 422 && body.message) {
            return { message: body.message };
        }
    } catch {
        // A lost connection, or a search the guest closed.
    }

    return { interrupted: true };
}
