import { useState } from 'react';

import { GALLERY_COPY } from './copy';
import { downloadPhotos } from './downloadPhotos';
import { canShareFile, shareFile } from './sharePhoto';
import type { SharedPhoto } from './sharePhoto';
import { useFramedPair } from './useFramedPair';
import { usePreparedFile } from './usePreparedFile';

type GalleryTab = {
    label: string;
    photo: SharedPhoto;
    saveLabel: string;
};

export function useGallery(photos: SharedPhoto[], roast: string[]) {
    const framed = useFramedPair(photos);
    const tabs = galleryTabs(photos, framed);
    const [selectedLabel, setSelectedLabel] = useState<string | null>(null);
    const [help, setHelp] = useState('');
    const [sharing, setSharing] = useState(false);
    const selected = tabs.find((tab) => tab.label === selectedLabel) ?? tabs[0];
    const selectedFile = usePreparedFile(selected.photo);

    const select = (label: string) => {
        setSelectedLabel(label);
        setHelp('');
    };

    const download = async (shots: SharedPhoto[]) => {
        setHelp('');
        await downloadPhotos(shots).catch(() => setHelp(GALLERY_COPY.downloadHelp));
    };

    const share = async () => {
        setHelp('');
        setSharing(true);
        const outcome = canShareFile(selectedFile) ? await shareFile(selectedFile) : 'unsupported';

        if (outcome === 'unsupported') {
            await downloadPhotos([selected.photo]).catch(() => undefined);
            setHelp(GALLERY_COPY.shareHelp);
        }

        setSharing(false);
    };

    return {
        tabs: tabs.length > 1 ? tabs : [],
        selected,
        roast: selected.label === GALLERY_COPY.after ? [] : roast,
        canDownloadBoth: photos.length > 1,
        help,
        sharing,
        shareReady: selectedFile !== null,
        select,
        share,
        save: () => download([selected.photo]),
        downloadBoth: () => download(photos.slice(0, 2)),
    };
}

function galleryTabs(photos: SharedPhoto[], framed: SharedPhoto | null): GalleryTab[] {
    const [before, after] = photos;

    if (!after) {
        return [{ label: GALLERY_COPY.save, photo: before, saveLabel: GALLERY_COPY.save }];
    }

    const shots = [
        { label: GALLERY_COPY.before, photo: before, saveLabel: GALLERY_COPY.save },
        { label: GALLERY_COPY.after, photo: after, saveLabel: GALLERY_COPY.save },
    ];

    return framed
        ? [{ label: GALLERY_COPY.framed, photo: framed, saveLabel: GALLERY_COPY.saveFramed }, ...shots]
        : shots;
}
