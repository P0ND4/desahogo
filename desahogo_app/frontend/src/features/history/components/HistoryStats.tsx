import {formatBytes, formatCount} from '../../../shared/lib/format'
import {formatDelta} from '../lib/history'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon, type IconName} from '../../../shared/components/atoms/Icon'
import {GROW_COLOR, SHRINK_COLOR} from './GrowthPanel'

interface HistoryStatsProps {
  free: number | null
  total: number | null
  /** Label of the change card, already localized (e.g. "Change · 7 days"). */
  changeLabel: string
  change: {delta: number, from: number, to: number} | null
  scans: number
  lastScanMs: number | null
}

function Card({icon, label, children}: {icon: IconName, label: string, children: React.ReactNode}) {
  return (
    <section className="rounded-3xl bg-surface ring-1 ring-white/[0.06] px-5 py-4 min-w-0 flex flex-col gap-1">
      <div className="flex items-center gap-2 text-[11px] uppercase tracking-wider text-muted">
        <Icon name={icon} size={13}/>
        <span className="truncate">{label}</span>
      </div>
      {children}
    </section>
  )
}

/** Header cards: free space now, its change over the period and how many scans are recorded. */
export function HistoryStats({free, total, changeLabel, change, scans, lastScanMs}: HistoryStatsProps) {
  const {t, locale} = useI18n()
  const day = new Intl.DateTimeFormat(locale, {day: 'numeric', month: 'short'})
  const dateTime = new Intl.DateTimeFormat(locale, {day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit'})
  return (
    <div className="grid gap-4 grid-cols-3">
      <Card icon="home" label={t('history.freeNow')}>
        <div className="text-3xl font-semibold tracking-tight gradient-text tabular-nums">{free === null ? '—' : formatBytes(free, locale)}</div>
        <div className="text-xs text-muted tabular-nums">{total ? t('history.freeOf', {total: formatBytes(total, locale)}) : ' '}</div>
      </Card>
      <Card icon="history" label={changeLabel}>
        {change ? (
          <>
            <div className="text-3xl font-semibold tracking-tight tabular-nums"
                 style={{color: change.delta < 0 ? GROW_COLOR : change.delta > 0 ? SHRINK_COLOR : undefined}}>
              {formatDelta(change.delta, locale)}
            </div>
            <div className="text-xs text-muted tabular-nums truncate">
              {t('history.changeRange', {from: day.format(change.from), to: day.format(change.to)})}
            </div>
          </>
        ) : (
          <>
            <div className="text-3xl font-semibold tracking-tight text-muted">—</div>
            <div className="text-xs text-muted truncate">{t('history.changeNone')}</div>
          </>
        )}
      </Card>
      <Card icon="clock" label={t('history.scans')}>
        <div className="text-3xl font-semibold tracking-tight tabular-nums">{formatCount(scans, locale)}</div>
        <div className="text-xs text-muted truncate">
          {lastScanMs ? t('history.lastScan', {date: dateTime.format(lastScanMs)}) : t('history.noScans')}
        </div>
      </Card>
    </div>
  )
}
