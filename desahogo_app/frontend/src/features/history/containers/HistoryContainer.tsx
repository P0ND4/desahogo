import {useCallback, useMemo, useState} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {filterSamples, freeChange, PERIODS, type Period} from '../lib/history'
import type {Overview} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useSharedScan} from '../../../app/providers/ScanContext'
import {useHistory} from '../hooks/useHistory'
import {useNow} from '../../../shared/hooks/useNow'
import {HistoryStats} from '../components/HistoryStats'
import {FreeSpaceChart} from '../components/FreeSpaceChart'
import {GrowthPanel} from '../components/GrowthPanel'
import {Segmented} from '../../../shared/components/molecules/Segmented'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

interface HistoryContainerProps {
  overview: Overview | null
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
  onGoToOverview: () => void
}

const PERIOD_KEY: Record<Period, string> = {'7d': 'd7', '30d': 'd30', '90d': 'd90', all: 'all'}

/** History section: free space over time and what grew between scans. */
export function HistoryContainer({overview, notify, describeError, onGoToOverview}: HistoryContainerProps) {
  const {t} = useI18n()
  const scan = useSharedScan()
  const h = useHistory(scan.result)
  const now = useNow(60_000)
  const [period, setPeriod] = useState<Period>('30d')

  const samples = useMemo(() => filterSamples(h.overview?.samples ?? [], period, now), [h.overview, period, now])
  const change = useMemo(() => {
    const c = freeChange(samples)
    return c ? {delta: c.delta, days: c.days, from: Date.parse(samples[0].at), to: Date.parse(samples[samples.length - 1].at)} : null
  }, [samples])

  const reveal = useCallback((path: string) => {
    backend.revealInFinder(path).catch(e => notify('error', describeError(errorMessage(e)) ?? t('errors.generic')))
  }, [notify, describeError, t])

  if (h.error && !h.overview) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center gap-4 px-8 pb-16 text-center">
        <span className="size-16 rounded-3xl bg-pink/12 text-pink grid place-items-center"><Icon name="alert" size={28}/></span>
        <h1 className="text-2xl font-semibold tracking-tight">{t('history.error')}</h1>
        <p className="text-sm text-muted max-w-sm">{describeError(h.error) ?? t('errors.generic')}</p>
        <Button variant="secondary" size="sm" icon="refresh" onClick={h.reload}>{t('history.retry')}</Button>
      </div>
    )
  }
  if (!h.overview) {
    return (
      <div className="flex-1 grid place-items-center text-sm text-muted">
        <span className="inline-flex items-center gap-2"><Icon name="refresh" size={15} className="animate-spin-slow"/>{t('history.loading')}</span>
      </div>
    )
  }

  const {snapshots} = h.overview
  const last = snapshots[snapshots.length - 1]
  const latestSample = h.overview.samples[h.overview.samples.length - 1]
  const free = overview?.diskFree ?? latestSample?.free ?? null
  const total = overview?.diskTotal ?? latestSample?.total ?? null
  const changeLabel = period === 'all' && change
    ? t('history.changeDays', {days: String(change.days)})
    : t('history.change', {period: t(`history.period.${PERIOD_KEY[period]}`)})

  return (
    <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin pl-1 pr-6 pb-6 pt-1 flex flex-col gap-4">
      <p className="text-sm text-muted px-1">{t('history.subtitle')}</p>
      <HistoryStats free={free} total={total} changeLabel={changeLabel} change={change} scans={snapshots.length}
                    lastScanMs={last ? Date.parse(last.takenAt) : null}/>
      <section className="rounded-3xl bg-surface ring-1 ring-white/[0.06] px-6 py-5 flex flex-col gap-4 min-w-0">
        <header className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-base font-semibold tracking-tight">{t('history.chartTitle')}</h2>
          <Segmented label={t('history.periodLabel')} value={period} onChange={setPeriod}
                     options={PERIODS.map(p => ({value: p, label: t(`history.period.${PERIOD_KEY[p]}`)}))}/>
        </header>
        {samples.length >= 2 ? (
          <FreeSpaceChart samples={samples}/>
        ) : (
          <p className="text-sm text-muted py-10 text-center max-w-md mx-auto leading-relaxed">{t('history.chartEmpty')}</p>
        )}
      </section>
      <GrowthPanel enough={snapshots.length >= 2} report={h.report} comparing={h.comparing}
                   error={h.compareError ? describeError(h.compareError) ?? t('errors.generic') : null}
                   mode={h.mode} onMode={h.setMode} onReveal={reveal} onGoToOverview={onGoToOverview}/>
    </div>
  )
}
