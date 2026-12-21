import ball from '../../gallery/assets/ball.png?url';
import { GALLERY_COPY } from '../../gallery/copy';
import { receiptSections, reportTitle, shortDate } from '../../gallery/damageReceipt';
import { reportDate, reportTime } from '../../gallery/reportDate';
import type { DamageDetails, GalleryReport } from '../../gallery/types';
import { Icon } from './Icon';

type Props = {
    report: GalleryReport;
    roast: string[];
    damage: DamageDetails;
    open: boolean;
    shareReady: boolean;
    failed: boolean;
    onRetry: () => void;
    onToggle: (open: boolean) => void;
    onShare: () => void;
};

export function DamageReport({ report, roast, damage, open, shareReady, failed, onRetry, onToggle, onShare }: Props) {
    return (
        <details className="wb-report" open={open} onToggle={(event) => onToggle(event.currentTarget.open)}>
            <summary>
                <span>{open ? GALLERY_COPY.hideReport : GALLERY_COPY.viewReport}</span>
                <Icon name="down" size={16} />
            </summary>
            <article className="wb-paper">
                <div className="wb-paper-top">
                    <strong>
                        {GALLERY_COPY.report.brandTop}
                        <br />
                        {GALLERY_COPY.report.brandBottom}
                    </strong>
                    <img src={ball} alt="" />
                </div>
                <h2>{reportTitle(report)}</h2>
                <div className="wb-paper-date">
                    <span>
                        {report.venue.toUpperCase()} / {shortDate(reportDate(report.captured_at) ?? '')}
                    </span>
                    <b>{reportTime(report.captured_at)}</b>
                </div>
                {receiptSections({ report, roast, damage }).map(([label, lines]) => (
                    <div key={label} className="wb-paper-section">
                        <h3>{label}</h3>
                        {lines.join('\n')}
                    </div>
                ))}
                <div className="wb-paper-end">
                    <div>
                        {GALLERY_COPY.report.signOff} / {reportDate(report.captured_at)}
                    </div>
                    {GALLERY_COPY.report.toast[0]}
                    <br />
                    {GALLERY_COPY.report.toast[1]}
                </div>
            </article>
            {failed ? (
                <div className="wb-report-failed" role="alert">
                    <p>{GALLERY_COPY.reportFailed}</p>
                    <button type="button" className="wb-primary" onClick={onRetry}>
                        {GALLERY_COPY.retry}
                    </button>
                </div>
            ) : (
                <button type="button" className="wb-primary" disabled={!shareReady} onClick={onShare}>
                    <Icon name="share" />
                    {GALLERY_COPY.shareReport}
                </button>
            )}
        </details>
    );
}
