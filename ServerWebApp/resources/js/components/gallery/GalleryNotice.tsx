import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ball from '../../gallery/assets/ball.png';
import sign from '../../gallery/assets/sign.svg?url';
import { GALLERY_COPY } from '../../gallery/copy';
import { Icon } from './Icon';

/** A whole page that only says what went wrong, under the ball: an expired link, a lost connection. */
export function GalleryNotice({
    galleryUrl,
    venue,
    title,
    message,
    header = true,
    children,
}: {
    galleryUrl: string | null;
    venue: string | null;
    title: string;
    message: string;
    /** A closed gallery shows no header: there is nowhere left to go. */
    header?: boolean;
    /** The way on, a primary button or link. */
    children?: ReactNode;
}) {
    return (
        <div className="wb">
            <Head title={GALLERY_COPY.title}>
                <meta name="theme-color" content="#000000" />
                <meta name="robots" content="noindex,nofollow" />
            </Head>

            <main className="wb-main">
                {header && (
                    <header className="wb-header">
                        {galleryUrl ? (
                            <div className="wb-headlinks">
                                <a href={galleryUrl}>
                                    <Icon name="prev" />
                                    {GALLERY_COPY.fullGallery}
                                </a>
                            </div>
                        ) : (
                            <span />
                        )}
                        <img src={sign} alt={GALLERY_COPY.brand} />
                    </header>
                )}

                <section className="wb-empty wb-expired">
                    <img className="wb-ball-small" src={ball} alt="" />
                    <h2>{title}</h2>
                    <p>{message}</p>
                    {children}
                </section>

                {venue && (
                    <footer className="wb-footer">
                        <span>{venue}</span>
                    </footer>
                )}
            </main>
        </div>
    );
}
