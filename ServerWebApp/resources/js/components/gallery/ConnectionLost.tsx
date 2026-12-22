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
    return (
        <GalleryNotice galleryUrl={galleryUrl} venue={venue} title={COPY.title} message={COPY.message}>
            <button type="button" className="wb-primary" disabled={connection.retrying} onClick={connection.retry}>
                {COPY.retry}
            </button>
        </GalleryNotice>
    );
}
