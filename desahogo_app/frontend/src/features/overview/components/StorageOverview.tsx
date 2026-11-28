import type {CategoryUsage} from '../../../shared/lib/types'
import {formatBytes, formatCount, durationParts} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Stat} from '../../../shared/components/molecules/Stat'

interface StorageOverviewProps {
  categories: CategoryUsage[]
  diskTotal: number
  diskFree: number
  files: number
  durationMs: number
  unreadable: number
  onSelect: (id: string) => void
}

const LEGEND_LIMIT = 7

/** Apple-style storage bar: every category, other volumes and free space, to scale. */
export function StorageOverview(props: StorageOverviewProps) {
  const {categories, diskTotal, diskFree, files, durationMs, unreadable, onSelect} = props
  const {t, locale, categoryName} = useI18n()
  const visible = categories.filter(c => c.bytes > 0)
  const scanned = visible.reduce((s, c) => s + c.bytes, 0)
  const total = Math.max(diskTotal, scanned + diskFree)
  const otherVolumes = Math.max(0, total - diskFree - scanned)
  const used = total - diskFree
  const pct = (b: number) => (total > 0 ? (b / total) * 100 : 0)
  const {m, s} = durationParts(durationMs)
  const duration = m > 0 ? t('duration.minutes', {m, s}) : t('duration.seconds', {s})

  return (
    <section className="rounded-3xl bg-surface/80 ring-1 ring-white/5 px-6 py-5 flex flex-col gap-4 min-w-0">
      <div className="flex items-end gap-4">
        <div className="flex-1 min-w-0">
          <h2 className="text-xs uppercase tracking-wider text-muted">{t('results.storageTitle')}</h2>
          <div className="text-2xl font-semibold tracking-tight mt-1 tabular-nums">
            {t('results.usedOf', {used: formatBytes(used, locale), total: formatBytes(total, locale)})}
          </div>
        </div>
        <div className="text-sm text-muted tabular-nums">{t('results.freeAmount', {size: formatBytes(diskFree, locale)})}</div>
      </div>

      <div className="flex h-4 w-full rounded-full overflow-hidden bg-white/[0.06] gap-[2px]">
        {visible.map(c => (
          <button key={c.id} onClick={() => onSelect(c.id)} title={`${categoryName(c)} · ${formatBytes(c.bytes, locale)}`}
                  className="no-drag h-full cursor-default hover:brightness-125 transition-[filter,width] duration-700"
                  style={{width: `${pct(c.bytes)}%`, background: c.color}}/>
        ))}
        {otherVolumes > 0 && (
          <div className="h-full bg-[repeating-linear-gradient(135deg,#5f6368_0_4px,#3c4043_4px_8px)]"
               style={{width: `${pct(otherVolumes)}%`}}
               title={`${t('results.otherVolumes')} · ${formatBytes(otherVolumes, locale)}`}/>
        )}
      </div>

      <div className="flex flex-wrap gap-x-5 gap-y-2 text-xs">
        {visible.slice(0, LEGEND_LIMIT).map(c => (
          <button key={c.id} onClick={() => onSelect(c.id)}
                  className="no-drag flex items-center gap-2 cursor-default text-muted hover:text-text">
            <span className="size-2.5 rounded-full" style={{background: c.color}}/>
            {categoryName(c)}
            <span className="tabular-nums text-text/80">{formatBytes(c.bytes, locale)}</span>
          </button>
        ))}
        {otherVolumes > 0 && (
          <span className="flex items-center gap-2 text-muted" title={t('results.otherVolumesHint')}>
            <span className="size-2.5 rounded-full bg-[#5f6368]"/>
            {t('results.otherVolumes')}
            <span className="tabular-nums text-text/80">{formatBytes(otherVolumes, locale)}</span>
          </span>
        )}
        <span className="flex items-center gap-2 text-muted">
          <span className="size-2.5 rounded-full bg-white/15"/>
          {t('results.free')}
          <span className="tabular-nums text-text/80">{formatBytes(diskFree, locale)}</span>
        </span>
      </div>

      <div className="grid grid-cols-3 gap-4 pt-3 border-t border-white/5">
        <Stat icon="file" label={t('results.statFiles')} value={formatCount(files, locale)}/>
        <Stat icon="clock" label={t('results.statTime')} value={duration}/>
        <Stat icon="lock" label={t('results.statUnreadable')} value={formatCount(unreadable, locale)}
              hint={unreadable > 0 ? t('results.statUnreadableHint') : undefined}/>
      </div>
    </section>
  )
}
