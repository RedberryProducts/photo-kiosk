import { router } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import { Modal } from './GalleryDialogs';
import { Icon } from './Icon';

type Props = {
    open: boolean;
    findUrl: string;
    initial: string;
    onClose: () => void;
};

/** "Find my photos": a report number opens its visit, words from the roast list the visits that have them. */
export function FindPhotos({ open, findUrl, initial, onClose }: Props) {
    return (
        <Modal open={open} title={GALLERY_COPY.list.findPhotos} className="wb-finder" onClose={onClose}>
            {open && <FindForm findUrl={findUrl} initial={initial} onFound={onClose} />}
        </Modal>
    );
}

function FindForm({ findUrl, initial, onFound }: { findUrl: string; initial: string; onFound: () => void }) {
    const [value, setValue] = useState(initial);
    const [warning, setWarning] = useState('');
    const [busy, setBusy] = useState(false);
    const copy = GALLERY_COPY.finder;

    async function submit(event: FormEvent) {
        event.preventDefault();
        setBusy(true);
        setWarning('');
        try {
            const result = await find(findUrl, value.trim());
            if ('url' in result) {
                onFound();
                router.visit(result.url);
            } else {
                setWarning(result.message);
            }
        } finally {
            setBusy(false);
        }
    }

    return (
        <form onSubmit={(event) => void submit(event)} aria-busy={busy}>
            <input
                // oxlint-disable-next-line jsx-a11y/no-autofocus -- the dialog exists to type into this field
                autoFocus
                aria-label={copy.label}
                maxLength={100}
                placeholder={window.innerWidth < 465 ? copy.placeholderShort : copy.placeholder}
                value={value}
                onChange={(event) => {
                    setValue(event.target.value);
                    setWarning('');
                }}
            />
            <div className="wb-warning" role="alert">
                {warning}
            </div>
            <button type="submit" className="wb-primary" disabled={busy}>
                <Icon name="find" />
                {copy.submit}
            </button>
        </form>
    );
}

async function find(findUrl: string, q: string): Promise<{ url: string } | { message: string }> {
    try {
        const response = await fetch(`${findUrl}?${new URLSearchParams({ q })}`, {
            headers: { Accept: 'application/json' },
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
        // Falls through to the general message.
    }

    return { message: GALLERY_COPY.finder.failed };
}
