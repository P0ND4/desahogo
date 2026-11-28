import type {DuplicatesReport} from '../../../shared/lib/types'
import type {SelectionTotals} from '../lib/duplicates'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface DuplicatesSummaryProps {
  report: DuplicatesReport
  totals: SelectionTotals
  canTrash: boolean
  trashing: boolean
  clones: boolean
  onKeepOldest: () => void
  onKeepNewest: () => void
  onRescan: () => void
  onTrash: () => void
}

/** Wasted space, current selection, quick selection helpers and the Trash action. */
export function DuplicatesSummary(props: DuplicatesSummaryProps) {
  const {report, totals, canTrash, trashing, clones, onKeepOldest, onKeepNewest, onRescan, onTrash} = props
  const {t, locale} = useI18n()
  const time = new Intl.DateTimeFormat(locale, {timeStyle: 'short'}).format(report.scannedAtMs)
  return (
    <section className="relative overflow-hidden rounded-3xl gradient-border px-6 py-5">
      <div className="pointer-events-none absolute -right-16 -top-16 size-56 rounded-full
                      bg-[radial-gradient(closest-side,rgba(155,114,203,0.35),transparent)]"/>
      <div className="relative flex items-start gap-6">
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 text-xs uppercase tracking-wider text-muted">
            <Icon name="copy" size={14} className="text-purple"/>{t('duplicates.wastedTitle')}
          </div>
          <div className="text-4xl font-semibold tracking-tight gradient-text mt-2 tabular-nums">
            {formatBytes(report.totalWastedBytes, locale)}
          </div>
          <p className="text-xs text-muted mt-2 leading-relaxed max-w-lg">
            {t('duplicates.wastedBody', {groups: formatCount(report.groups.length, locale)})}
          </p>
          <p className="text-[11px] text-muted mt-1">
            {t('duplicates.scannedAt', {time, count: formatCount(report.filesExamined, locale)})}
          </p>
        </div>
        <div className="text-right shrink-0">
          <div className="text-[11px] uppercase tracking-wider text-muted">{t('duplicates.selectedLabel')}</div>
          <div className="text-2xl font-semibold tabular-nums mt-1.5">{formatBytes(totals.bytes, locale)}</div>
          <div className="text-[11px] text-muted tabular-nums">
            {t('duplicates.copies', {count: formatCount(totals.files, locale)})}
          </div>
        </div>
      </div>
      {clones && (
        <p className="relative mt-3 text-[11px] text-muted flex items-start gap-1.5 max-w-xl">
          <Icon name="layers" size={13} className="text-blue shrink-0 mt-px"/>{t('duplicates.cloneNote')}
        </p>
      )}
      <div className="relative flex items-center gap-2 mt-4 flex-wrap">
        <Button variant="secondary" size="sm" icon="clock" disabled={trashing} onClick={onKeepOldest}>{t('duplicates.keepOldest')}</Button>
        <Button variant="secondary" size="sm" icon="sparkles" disabled={trashing} onClick={onKeepNewest}>{t('duplicates.keepNewest')}</Button>
        <Button variant="ghost" size="sm" icon="refresh" disabled={trashing} onClick={onRescan}>{t('duplicates.rescan')}</Button>
        <span className="flex-1"/>
        <Button variant="primary" size="sm" icon="trash" disabled={!canTrash || trashing} onClick={onTrash}
                className="min-w-[160px]">
          {trashing ? t('duplicates.moving') : t('duplicates.moveToTrash')}
        </Button>
      </div>
    </section>
  )
}
