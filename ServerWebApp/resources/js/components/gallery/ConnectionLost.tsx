import { useEffect, useRef } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import type { useConnectionLost } from '../../gallery/useConnectionLost';
import { GalleryNotice } from './GalleryNotice';

const COPY = GALLERY_COPY.offline;

/** Handoff screen 24: the next page didn't arrive. Try again asks for the same page once more. */
export function ConnectionLost({
    galleryUrl,
    venue,
    connection,
}: {
    galleryUrl: string | null;
    venue: string | null;
    connection: ReturnType<typeof useConnectionLost>;
}) {
    // The control the guest used is gone with the page, so the focus goes to the way on.
    const retry = useRef<HTMLButtonElement>(null);
    useEffect(() => retry.current?.focus(), []);

    return (
        <GalleryNotice galleryUrl={galleryUrl} venue={venue} title={COPY.title} message={COPY.message}>
            <button
                ref={retry}
                type="button"
                className="wb-primary"
                // Not disabled: a disabled button loses the focus, and a try that fails again keeps this screen.
                aria-disabled={connection.retrying}
                onClick={connection.retry}
            >
                {COPY.retry}
            </button>
        </GalleryNotice>
    );
}
