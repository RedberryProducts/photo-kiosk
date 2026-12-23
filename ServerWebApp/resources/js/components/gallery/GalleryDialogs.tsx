import type { ReactNode } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import { socialLinks } from '../../gallery/socialLinks';
import type { View } from '../../gallery/types';
import type { GalleryDialog } from '../../gallery/useGallery';
import { useLatest } from '../../gallery/useLatest';
import { useModal } from '../../gallery/useModal';
import { Icon } from './Icon';

type Props = {
    dialog: GalleryDialog | null;
    view: View;
    /** The report number as printed, like 0007. */
    reportNumber: string;
    pageUrl: string;
    previewUrl: string | null;
    storyUrl: string | null;
    receiptUrl: string | null;
    feedback: string;
    onClose: () => void;
    onInstagram: () => void;
    onCopyPhoto: () => void;
    onSaveStory: () => void;
    onSaveReport: () => void;
};

export function GalleryDialogs(props: Props) {
    const titles = {
        share: GALLERY_COPY.sharePhoto,
        story: GALLERY_COPY.instagramStories,
        report: GALLERY_COPY.damageReport,
    };
    const shown = useLatest(props.dialog);

    return (
        <Modal
            open={props.dialog !== null}
            title={shown ? titles[shown] : ''}
            className={shown === 'report' ? 'wb-report-dialog' : undefined}
            onClose={props.onClose}
        >
            {shown === 'share' && <ShareContent {...props} />}
            {shown === 'story' && <StoryContent {...props} />}
            {shown === 'report' && <ReportContent {...props} />}
        </Modal>
    );
}

export function Modal({
    open,
    title,
    className,
    onClose,
    children,
}: {
    open: boolean;
    title: string;
    className?: string;
    onClose: () => void;
    children: ReactNode;
}) {
    const ref = useModal(open, onClose);

    return (
        <dialog ref={ref} aria-label={title} className={className}>
            <button type="button" className="wb-close" aria-label={GALLERY_COPY.close} onClick={onClose}>
                <Icon name="close" />
            </button>
            <h2>{title}</h2>
            {children}
        </dialog>
    );
}

function ShareContent({ view, reportNumber, pageUrl, previewUrl, feedback, onInstagram, onCopyPhoto }: Props) {
    const name = GALLERY_COPY.photoNames[view];

    return (
        <>
            <div className="wb-share-preview">
                {previewUrl && <img src={previewUrl} alt={name} />}
                <div>
                    <b>{name}</b>
                    <br />
                    <span>{GALLERY_COPY.reportShort(reportNumber)}</span>
                </div>
            </div>
            <button type="button" className="wb-primary wb-ig-alt" onClick={onInstagram}>
                <Icon name="instagram" size={21} />
                {GALLERY_COPY.instagramStories}
            </button>
            <div className="wb-social">
                {socialLinks(pageUrl).map((link) => (
                    <a
                        key={link.name}
                        href={link.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        aria-label={`${GALLERY_COPY.shareVia} ${link.name}`}
                    >
                        {link.name}
                        <Icon name="next" size={16} />
                    </a>
                ))}
            </div>
            <button type="button" className="wb-secondary wb-clipboard" onClick={onCopyPhoto}>
                <Icon name="copy" />
                {GALLERY_COPY.copyPhoto}
            </button>
            <div className="wb-feedback" role="status">
                {feedback}
            </div>
        </>
    );
}

function StoryContent({ storyUrl, reportNumber, onSaveStory }: Props) {
    return (
        <>
            <div className="wb-story-card">
                {storyUrl && <img src={storyUrl} alt={GALLERY_COPY.storyAlt(reportNumber)} />}
                <div>
                    <b>{GALLERY_COPY.readyForStories}</b>
                    <p>{GALLERY_COPY.storyHelp}</p>
                    <span>{GALLERY_COPY.storySize}</span>
                </div>
            </div>
            <button type="button" className="wb-primary" onClick={onSaveStory}>
                <Icon name="save" />
                {GALLERY_COPY.saveStory}
            </button>
            <p className="wb-hold">{GALLERY_COPY.holdToSave}</p>
        </>
    );
}

function ReportContent({ receiptUrl, reportNumber, onSaveReport }: Props) {
    return (
        <>
            <div className="wb-receipt-image">
                {receiptUrl && <img src={receiptUrl} alt={`${GALLERY_COPY.damageReport} #${reportNumber}`} />}
            </div>
            <button type="button" className="wb-primary" onClick={onSaveReport}>
                <Icon name="save" />
                {GALLERY_COPY.saveReport}
            </button>
        </>
    );
}
