import { router, useRemember } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';

import { GALLERY_COPY } from './copy';
import { drawDamageReceipt } from './damageReceipt';
import { copyImage, copyText, shareFile } from './device';
import { saveFile } from './files';
import type { GalleryProps, View } from './types';
import { reportDate, reportTime } from './reportDate';
import { useFramedImages } from './useFramedImages';
import { useLatest } from './useLatest';
import { useObjectUrl } from './useObjectUrl';
import { useToast } from './useToast';

export type GalleryDialog = 'share' | 'story' | 'report';

type Notice = { kind: 'message'; text: string } | { kind: 'storyMissing' } | null;

export function useGallery({ photos, roast, report, damage }: GalleryProps) {
    const baseName = report.number ? `WB-${report.number}` : 'wrecking-ball';
    const receipt = useReceipt({ report, roast, damage }, `${baseName}-damage-report.jpg`);
    const toast = useToast();
    // Remembered in the history entry, so Back to this visit shows the shot the guest was on.
    const [view, setView] = useRemember<View>('pair', 'gallery-view');
    const [dialog, setDialog] = useState<GalleryDialog | null>(null);
    const [notice, setNotice] = useState<Notice>(null);
    const [dialogFeedback, setDialogFeedback] = useState('');
    const [downloadsOpen, setDownloadsOpen] = useState(false);
    const [reportOpen, setReportOpen] = useState(false);

    const framed = useFramedImages(photos, baseName, view, downloadsOpen);
    const images = framed.state.status === 'ready' ? framed.state.images : null;
    const closeDialog = useCallback(() => setDialog(null), []);
    const shownDialog = useLatest(dialog);
    const storyUrl = useObjectUrl(shownDialog === 'story' ? (images?.story ?? null) : null);
    const receiptUrl = useObjectUrl(shownDialog === 'report' ? receipt.ready : null);

    const openDialog = (next: GalleryDialog) => {
        setDialogFeedback('');
        setDialog(next);
    };

    const select = (next: View) => {
        setView(next);
        setNotice(null);
        setDownloadsOpen(false);
    };

    const instagramStories = async () => {
        if (!images) {
            return;
        }
        setDialog(null);
        const outcome = await shareFile(images.story);
        if (outcome === 'cancelled') {
            setNotice({ kind: 'storyMissing' });
        }
        if (outcome === 'unsupported') {
            openDialog('story');
        }
    };

    const share = async () => {
        if (!images) {
            return;
        }
        const outcome = await shareFile(images.photo);
        if (outcome === 'unsupported') {
            openDialog('share');
        }
    };

    const copyPhoto = async (fromDialog: boolean) => {
        if (!images) {
            return;
        }
        const text = (await copyImage(images.photo)) ? GALLERY_COPY.photoCopied : GALLERY_COPY.copyBlocked;
        if (fromDialog) {
            setDialogFeedback(text);
        } else {
            setNotice({ kind: 'message', text });
        }
    };

    const copyRoast = async () => {
        if (await copyText(roast.join('\n'))) {
            toast.show(GALLERY_COPY.roastCopied);
            return;
        }
        // The clipboard is blocked: the roast's lines are selected instead, without the button's label, for the
        // guest to copy themselves.
        const lines = document.querySelectorAll('.wb-roast p');
        const selection = window.getSelection();
        if (lines.length > 0 && selection) {
            const range = document.createRange();
            const last = lines[lines.length - 1];
            range.setStart(lines[0], 0);
            range.setEnd(last, last.childNodes.length);
            selection.removeAllRanges();
            selection.addRange(range);
        }
        toast.show(GALLERY_COPY.roastCopyBlocked);
    };

    const shareReport = async () => {
        if (receipt.ready && (await shareFile(receipt.ready)) === 'unsupported') {
            openDialog('report');
        }
    };

    return {
        view,
        date: reportDate(report.captured_at),
        time: reportTime(report.captured_at),
        tabs: photos.length > 1 ? (['pair', 'before', 'after'] as View[]) : [],
        framed: framed.state,
        retry: () => router.reload({ only: ['photos'], onFinish: framed.retry }),
        ready: images !== null,
        previewUrl: framed.state.status === 'ready' ? framed.state.preview : null,
        storyUrl,
        receiptUrl,
        receiptReady: receipt.ready !== null,
        receiptFailed: receipt.failed,
        retryReceipt: receipt.prepare,
        dialog,
        dialogFeedback,
        notice,
        toast: toast.message,
        downloadsOpen,
        setDownloadsOpen,
        reportOpen,
        toggleReport: (open: boolean) => {
            setReportOpen(open);
            if (open) {
                receipt.prepare();
            }
        },
        // A shared link opens the visit itself, without the face or the list it was opened from.
        pageUrl: typeof window === 'undefined' ? '' : window.location.origin + window.location.pathname,
        select,
        closeDialog,
        openStoryHelp: () => openDialog('story'),
        instagramStories,
        share,
        copyPhoto,
        copyRoast,
        shareReport,
        save: () => images && saveFile(images.photo),
        singles: framed.singles,
        saveSingle: (single: 'before' | 'after') => {
            const file = framed.singles[single];
            if (file) saveFile(file);
        },
        saveStory: () => images && saveFile(images.story),
        saveReport: () => receipt.ready && saveFile(receipt.ready),
    };
}

function useReceipt({ report, roast, damage }: Pick<GalleryProps, 'report' | 'roast' | 'damage'>, name: string) {
    const [ready, setReady] = useState<File | null>(null);
    const [requested, setRequested] = useState(false);
    const [failed, setFailed] = useState(false);

    useEffect(() => {
        if (!requested || !damage) {
            return;
        }
        let active = true;
        drawDamageReceipt({ report, roast, damage }, name)
            .then((file) => active && setReady(file))
            .catch(() => {
                if (active) {
                    setFailed(true);
                    setRequested(false);
                }
            });

        return () => {
            active = false;
        };
    }, [requested, report, roast, damage, name]);

    const prepare = () => {
        setFailed(false);
        setRequested(true);
    };

    return { ready, failed, prepare };
}
