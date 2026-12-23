import '../gallery/gallery.css';
import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { DamageReport } from '../components/gallery/DamageReport';
import { Finder, type FinderStart } from '../components/gallery/Finder';
import { GalleryDialogs } from '../components/gallery/GalleryDialogs';
import { Icon } from '../components/gallery/Icon';
import { WhichOneAreYou } from '../components/gallery/WhichOneAreYou';
import sign from '../gallery/assets/sign.svg?url';
import { GALLERY_COPY } from '../gallery/copy';
import { reportTitle } from '../gallery/damageReceipt';
import type { GalleryProps } from '../gallery/types';
import { useGallery } from '../gallery/useGallery';
import { useFacesArriving } from '../gallery/useFacesArriving';
import { useConnectionLost } from '../gallery/useConnectionLost';
import { ConnectionLost } from '../components/gallery/ConnectionLost';

export default function Gallery(props: GalleryProps) {
    const { roast, report, damage, galleryUrl, fullGalleryUrl, previousUrl, nextUrl, people, faces, guest } = props;
    const gallery = useGallery(props);
    const [finding, setFinding] = useState<FinderStart | null>(null);
    const title = reportTitle(report);
    const photoName = GALLERY_COPY.photoNames[gallery.view];
    const connection = useConnectionLost();
    // Checks in the background wait while the connection is lost, so they can't bring back the page left behind.
    const facesArriving = useFacesArriving((faces?.recognizing ?? false) && !connection.lost);

    if (connection.lost) {
        const venue = report.venue + (gallery.date ? ` \u00a0 / \u00a0 ${gallery.date}` : '');
        return <ConnectionLost galleryUrl={fullGalleryUrl ?? galleryUrl} venue={venue} connection={connection} />;
    }

    return (
        <div className="wb">
            <Head title={GALLERY_COPY.title}>
                <meta name="theme-color" content="#000000" />
                <meta name="robots" content="noindex,nofollow" />
            </Head>

            <main className="wb-main">
                <header className="wb-header">
                    {galleryUrl ? (
                        <div className="wb-headlinks">
                            <a href={galleryUrl}>
                                <Icon name="prev" />
                                {fullGalleryUrl ? GALLERY_COPY.backToResults : GALLERY_COPY.fullGallery}
                            </a>
                            {fullGalleryUrl && <a href={fullGalleryUrl}>{GALLERY_COPY.fullGallery}</a>}
                        </div>
                    ) : (
                        <span />
                    )}
                    <img src={sign} alt={GALLERY_COPY.brand} />
                </header>

                <section className="wb-detail">
                    <figure className="wb-preview">
                        {gallery.framed.status === 'ready' && gallery.previewUrl && (
                            <img key={gallery.view} src={gallery.previewUrl} alt={`${photoName}, ${title}`} />
                        )}
                        {gallery.framed.status !== 'ready' && <div className="wb-preview-state" />}
                    </figure>

                    <div className="wb-tools">
                        <div className="wb-meta">
                            <h1>{title}</h1>
                            <span>
                                {report.venue}
                                {gallery.time && ` \u00a0 / \u00a0 ${gallery.time}`}
                            </span>
                        </div>

                        {gallery.tabs.length > 0 && (
                            <div className="wb-tabs" role="group" aria-label={GALLERY_COPY.photoView}>
                                {gallery.tabs.map((view) => (
                                    <button
                                        key={view}
                                        type="button"
                                        aria-pressed={gallery.view === view}
                                        onClick={() => gallery.select(view)}
                                    >
                                        {GALLERY_COPY.tabs[view]}
                                    </button>
                                ))}
                            </div>
                        )}

                        {roast.length > 0 && (
                            <blockquote className="wb-roast">
                                {roast.map((line, index) => (
                                    <p key={index}>{index === roast.length - 1 ? <b>{line}</b> : line}</p>
                                ))}
                                <button
                                    type="button"
                                    aria-label={GALLERY_COPY.copyRoast}
                                    onClick={() => void gallery.copyRoast()}
                                >
                                    <Icon name="copy" />
                                    <span>{GALLERY_COPY.copyRoast}</span>
                                </button>
                            </blockquote>
                        )}

                        <button
                            type="button"
                            className="wb-primary wb-ig"
                            disabled={!gallery.ready}
                            onClick={() => void gallery.instagramStories()}
                        >
                            <Icon name="instagram" size={21} />
                            {GALLERY_COPY.instagramStories}
                        </button>

                        <div className="wb-actions">
                            <button type="button" disabled={!gallery.ready} onClick={() => void gallery.share()}>
                                <Icon name="share" />
                                {GALLERY_COPY.share}
                            </button>
                            <button
                                type="button"
                                className="wb-copy-photo"
                                disabled={!gallery.ready}
                                onClick={() => void gallery.copyPhoto(false)}
                            >
                                <Icon name="copy" size={16} />
                                {GALLERY_COPY.copyPhoto}
                            </button>
                            <button type="button" disabled={!gallery.ready} onClick={gallery.save}>
                                <Icon name="save" />
                                {GALLERY_COPY.save}
                            </button>
                        </div>

                        <div className="wb-status" role="status">
                            {gallery.framed.status === 'loading' && GALLERY_COPY.loading}
                            {gallery.framed.status === 'failed' && (
                                <>
                                    {GALLERY_COPY.failed}{' '}
                                    <button type="button" onClick={gallery.retry}>
                                        {GALLERY_COPY.retry}
                                    </button>
                                </>
                            )}
                            {gallery.notice?.kind === 'message' && gallery.notice.text}
                            {gallery.notice?.kind === 'storyMissing' && (
                                <button type="button" onClick={gallery.openStoryHelp}>
                                    {GALLERY_COPY.storyMissing}
                                </button>
                            )}
                        </div>

                        {damage && (
                            <DamageReport
                                report={report}
                                roast={roast}
                                damage={damage}
                                open={gallery.reportOpen}
                                shareReady={gallery.receiptReady}
                                failed={gallery.receiptFailed}
                                onRetry={gallery.retryReceipt}
                                onToggle={gallery.toggleReport}
                                onShare={() => void gallery.shareReport()}
                            />
                        )}

                        {gallery.tabs.length > 0 && (
                            <details
                                className="wb-downloads"
                                open={gallery.downloadsOpen}
                                onToggle={(event) => gallery.setDownloadsOpen(event.currentTarget.open)}
                            >
                                <summary>{GALLERY_COPY.downloadBoth}</summary>
                                <button
                                    type="button"
                                    disabled={!gallery.ready}
                                    onClick={() => gallery.saveSingle('before')}
                                >
                                    {GALLERY_COPY.saveBefore}
                                </button>
                                <button
                                    type="button"
                                    disabled={!gallery.ready}
                                    onClick={() => gallery.saveSingle('after')}
                                >
                                    {GALLERY_COPY.saveAfter}
                                </button>
                                <p className="wb-note">{GALLERY_COPY.saveBlocked}</p>
                            </details>
                        )}

                        {(previousUrl || nextUrl) && (
                            <nav className="wb-nav" aria-label={GALLERY_COPY.reportNav}>
                                {previousUrl ? (
                                    <a href={previousUrl}>
                                        <Icon name="prev" />
                                        {GALLERY_COPY.previous}
                                    </a>
                                ) : (
                                    <span />
                                )}
                                {nextUrl && (
                                    <a href={nextUrl}>
                                        {GALLERY_COPY.next}
                                        <Icon name="next" />
                                    </a>
                                )}
                            </nav>
                        )}
                    </div>
                </section>

                {faces && !(facesArriving && people.length === 0) && (
                    <WhichOneAreYou
                        // Faces that arrive later start the picker afresh, so one face is picked for the guest.
                        key={people.map((person) => person.guest_id).join()}
                        people={people}
                        links={faces}
                        guest={guest}
                        listUrl={galleryUrl}
                        onSelfie={() => setFinding('selfie')}
                    />
                )}

                <footer className="wb-footer">
                    <span>
                        {report.venue}
                        {gallery.date && ` \u00a0 / \u00a0 ${gallery.date}`}
                    </span>
                </footer>
            </main>

            <GalleryDialogs
                dialog={gallery.dialog}
                view={gallery.view}
                reportNumber={report.number ?? ''}
                pageUrl={gallery.pageUrl}
                previewUrl={gallery.previewUrl}
                storyUrl={gallery.storyUrl}
                receiptUrl={gallery.receiptUrl}
                feedback={gallery.dialogFeedback}
                onClose={gallery.closeDialog}
                onInstagram={() => void gallery.instagramStories()}
                onCopyPhoto={() => void gallery.copyPhoto(true)}
                onSaveStory={gallery.saveStory}
                onSaveReport={gallery.saveReport}
            />

            {faces && (
                <Finder
                    start={finding}
                    findUrl={faces.findUrl}
                    selfieUrl={faces.selfieUrl}
                    initial=""
                    listUrl={galleryUrl}
                    onClose={() => setFinding(null)}
                />
            )}

            <div className="wb-toast" role="status">
                {gallery.toast}
            </div>
        </div>
    );
}
