import { Head } from '@inertiajs/react';

import { GALLERY_COPY } from '../gallery/copy';
import type { SharedPhoto } from '../gallery/sharePhoto';
import { useGallery } from '../gallery/useGallery';

interface Props {
    photos: SharedPhoto[];
    roast: string[];
}

const BUTTON = 'grid min-h-12 w-full place-items-center border-2 border-[#f8e655] active:scale-[.98]';
const ACTION = `${BUTTON} px-3 text-[clamp(15px,4.4vw,19px)] lg:text-lg`;

export default function Gallery({ photos, roast }: Props) {
    const gallery = useGallery(photos, roast);

    return (
        <>
            <Head title={GALLERY_COPY.title}>
                <meta name="theme-color" content="#000000" />
            </Head>

            <div className="min-h-dvh bg-black">
                <main className="mx-auto flex min-h-dvh max-w-[480px] flex-col bg-black p-4 pb-8 text-center font-[Sora,sans-serif] font-bold text-[#f8e655] lg:grid lg:max-w-6xl lg:grid-cols-[minmax(0,1fr)_400px] lg:grid-rows-[auto_1fr] lg:gap-x-14 lg:px-10 lg:py-10">
                    <div className="lg:col-start-2 lg:row-start-1">
                        <header className="mb-4 flex items-center justify-between gap-2">
                            <img
                                src="/gallery/redberry.svg"
                                alt="Redberry"
                                width={110}
                                className="h-auto w-[30%] max-w-[120px]"
                            />
                            <span className="text-[clamp(12px,3.6vw,16px)]">{GALLERY_COPY.ready}</span>
                        </header>

                        {gallery.tabs.length > 0 && (
                            <nav className="mb-4 flex gap-1.5">
                                {gallery.tabs.map((tab) => (
                                    <button
                                        key={tab.label}
                                        type="button"
                                        aria-pressed={gallery.selected.label === tab.label}
                                        onClick={() => gallery.select(tab.label)}
                                        className={`${BUTTON} px-1 text-[clamp(12px,3.6vw,17px)] whitespace-nowrap lg:text-base aria-pressed:bg-[#f8e655] aria-pressed:text-black`}
                                    >
                                        {tab.label}
                                    </button>
                                ))}
                            </nav>
                        )}
                    </div>

                    <img
                        src={gallery.selected.photo.url}
                        alt={gallery.selected.label}
                        className="mx-auto max-h-[min(60dvh,640px)] w-full object-contain lg:sticky lg:top-10 lg:col-start-1 lg:row-span-2 lg:row-start-1 lg:max-h-[calc(100dvh-5rem)]"
                    />

                    <div className="flex flex-1 flex-col lg:col-start-2 lg:row-start-2">
                        {gallery.roast.length > 0 && <RoastLines lines={gallery.roast} />}

                        <div className="mt-5 flex flex-col gap-3">
                            <button
                                type="button"
                                onClick={() => void gallery.share()}
                                disabled={gallery.sharing || !gallery.shareReady}
                                className={`${ACTION} bg-[#f8e655] text-black disabled:opacity-70`}
                            >
                                {GALLERY_COPY.share}
                            </button>

                            <p role="status" className="min-h-0 text-[13px] empty:hidden">
                                {gallery.help}
                            </p>

                            <button type="button" onClick={() => void gallery.save()} className={ACTION}>
                                {gallery.selected.saveLabel}
                            </button>

                            {gallery.canDownloadBoth && (
                                <button type="button" onClick={() => void gallery.downloadBoth()} className={ACTION}>
                                    {GALLERY_COPY.saveBoth}
                                </button>
                            )}
                        </div>

                        <p className="mt-5 text-[13px] text-white">{GALLERY_COPY.shareConsent}</p>

                        <footer className="mt-auto pt-8 text-xs text-[#a9a9a9]">{GALLERY_COPY.footer}</footer>
                    </div>
                </main>
            </div>
        </>
    );
}

function RoastLines({ lines }: { lines: string[] }) {
    const setup = lines.slice(0, -1);
    const punchline = lines.at(-1);

    return (
        <section className="mt-5 border-y-2 border-dashed border-[#f8e655]/60 py-4">
            <h2 className="mb-2 text-[11px] tracking-[.18em] uppercase">{GALLERY_COPY.assessment}</h2>
            {setup.map((line) => (
                <p key={line} className="text-[clamp(15px,4.4vw,18px)] leading-snug text-white">
                    {line}
                </p>
            ))}
            <p className="mt-1 text-[clamp(20px,6vw,26px)] leading-tight uppercase">{punchline}</p>
        </section>
    );
}
