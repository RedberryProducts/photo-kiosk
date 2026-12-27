import '../gallery/gallery.css';
import '../gallery/publicGallery.css';

import { useEffect } from 'react';

import { GalleryNotice } from '../components/gallery/GalleryNotice';

export default function GalleryUploading() {
    useEffect(() => {
        const timer = window.setTimeout(() => window.location.reload(), 30000);
        return () => window.clearTimeout(timer);
    }, []);

    return (
        <GalleryNotice
            galleryUrl={null}
            venue={null}
            title="Images are being uploaded"
            message="This page will refresh automatically. You can also scan your QR code again later."
        />
    );
}
