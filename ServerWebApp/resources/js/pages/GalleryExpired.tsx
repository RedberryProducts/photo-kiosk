import '../gallery/gallery.css';
import '../gallery/publicGallery.css';

import { GalleryNotice } from '../components/gallery/GalleryNotice';
import { GALLERY_COPY } from '../gallery/copy';

const COPY = GALLERY_COPY.expired;

/** A visit link that leads nowhere, whether it expired or never existed. */
export default function GalleryExpired({ galleryUrl, venue }: { galleryUrl: string | null; venue: string | null }) {
    return (
        <GalleryNotice galleryUrl={galleryUrl} venue={venue} title={COPY.title} message={COPY.message}>
            {galleryUrl && (
                <a className="wb-primary" href={galleryUrl}>
                    {GALLERY_COPY.fullGallery}
                </a>
            )}
        </GalleryNotice>
    );
}
