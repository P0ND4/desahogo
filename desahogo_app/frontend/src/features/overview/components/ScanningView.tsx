import type {Category, ScanProgress} from '../../../shared/lib/types'
import {durationParts, formatBytes, formatCount, formatPercent, percentOf, shortenPath} from '../../../shared/lib/format'
import {filesPerSecond, scanFraction} from '../lib/progress'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useNow} from '../../../shared/hooks/useNow'
import {Button} from '../../../shared/components/atoms/Button'
import {Bar} from '../../../shared/components/atoms/Bar'
import {categoryIcon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {Stat} from '../../../shared/components/molecules/Stat'
import {StorageRing} from './StorageRing'

interface ScanningViewProps {
  progress: ScanProgress | null
  startedAt: number | null
  diskUsed: number
  categories: Category[]
  home: string
  onCancel: () => void
}

const LIVE_LIMIT = 8

export function ScanningView({progress, startedAt, diskUsed, categories, home, onCancel}: ScanningViewProps) {
  const {t, locale, categoryName} = useI18n()
  const now = useNow()
  const bytes = progress?.bytes ?? 0
  const files = progress?.files ?? 0
  const fraction = scanFraction(bytes, diskUsed, progress?.done ?? false)
  const elapsedMs = startedAt ? Math.max(0, now - startedAt) : 0
  const {m, s} = durationParts(elapsedMs)
  const live = (progress?.categories ?? []).slice(0, LIVE_LIMIT)
  const maxLive = live[0]?.bytes ?? 0
  const meta = (id: string) => categories.find(c => c.id === id) ?? {id, name: id, description: '', color: '#9AA0A6', reclaimable: false}

  return (
    <div className="flex-1 min-h-0 flex items-center justify-center px-6 pb-6">
      <div className="w-full max-w-[1120px] grid gap-4 grid-cols-[minmax(0,5fr)_minmax(0,6fr)]">
        <section className="rounded-3xl bg-surface/80 ring-1 ring-white/5 p-8 flex flex-col items-center text-center">
          <StorageRing size={240} total={1} spinning={fraction === null}
                       segments={fraction === null ? [] : [{key: 'scan', color: 'url(#ring-g)', bytes: fraction}]}>
            <div>
              <div className="text-5xl font-semibold tabular-nums tracking-tight">
                {fraction === null ? formatBytes(bytes, locale) : formatPercent(fraction, locale)}
              </div>
              <div className="text-xs text-muted mt-2 max-w-40">
                {t('scan.analyzed', {scanned: formatBytes(bytes, locale), used: formatBytes(diskUsed, locale)})}
              </div>
            </div>
          </StorageRing>
          <h2 className="text-2xl font-semibold tracking-tight mt-7">
            {t('scan.titleStart')} <span className="gradient-text">{t('scan.titleAccent')}</span>
          </h2>
          <div className="w-full mt-5 rounded-2xl bg-white/[0.04] px-4 py-3 text-left">
            <div className="text-[11px] uppercase tracking-wider text-muted">{t('scan.current')}</div>
            <div className="text-xs mt-1 truncate font-mono text-text/80 h-4" title={progress?.currentPath}>
              {progress?.currentPath ? shortenPath(progress.currentPath, home) : t('scan.starting')}
            </div>
            <div className="mt-3 h-1 rounded-full shimmer opacity-80"/>
          </div>
          <div className="flex-1 min-h-4"/>
          <Button variant="ghost" size="sm" onClick={onCancel}>{t('scan.cancel')}</Button>
        </section>

        <section className="rounded-3xl bg-surface/80 ring-1 ring-white/5 p-6 flex flex-col min-h-[460px]">
          <h2 className="text-xs uppercase tracking-wider text-muted">{t('scan.liveTitle')}</h2>
          <div className="flex-1 mt-4 space-y-3">
            {live.length === 0 && (
              <div className="h-full grid place-items-center text-sm text-muted text-center">{t('scan.liveEmpty')}</div>
            )}
            {live.map(c => {
              const cat = meta(c.id)
              return (
                <div key={c.id} className="flex items-center gap-3">
                  <IconChip icon={categoryIcon(c.id)} color={cat.color} size="sm"/>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-baseline gap-2">
                      <span className="text-sm truncate">{categoryName(cat)}</span>
                      <span className="flex-1"/>
                      <span className="text-sm tabular-nums">{formatBytes(c.bytes, locale)}</span>
                    </div>
                    <div className="mt-1.5"><Bar percent={percentOf(c.bytes, maxLive)} color={cat.color} height={4}/></div>
                  </div>
                </div>
              )
            })}
          </div>
          <div className="grid grid-cols-3 gap-4 pt-4 mt-4 border-t border-white/5">
            <Stat icon="file" label={t('scan.filesLabel')} value={formatCount(files, locale)}/>
            <Stat icon="clock" label={t('scan.elapsed')}
                  value={m > 0 ? t('duration.minutes', {m, s}) : t('duration.seconds', {s})}/>
            <Stat icon="caches" label={t('scan.speed')}
                  value={t('scan.speedValue', {count: formatCount(filesPerSecond(files, elapsedMs), locale)})}/>
          </div>
        </section>
      </div>
    </div>
  )
}
