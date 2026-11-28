import {COMPARE_MODES, deltaPercent, formatDelta, type CompareMode} from '../lib/history'
import {formatBytes} from '../../../shared/lib/format'
import type {CategoryDelta, FolderDelta, GrowthReport} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Segmented} from '../../../shared/components/molecules/Segmented'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

/** Growth is pink, a decrease green. */
export const GROW_COLOR = '#d96570'
export const SHRINK_COLOR = '#5bb974'

interface GrowthPanelProps {
  /** Fewer than two scans: nothing to compare yet. */
  enough: boolean
  report: GrowthReport | null
  comparing: boolean
  error: string | null
  mode: CompareMode
  onMode: (mode: CompareMode) => void
  onReveal: (path: string) => void
  onGoToOverview: () => void
}

/** "What grew": folders and categories that changed between two scans. */
export function GrowthPanel({enough, report, comparing, error, mode, onMode, onReveal, onGoToOverview}: GrowthPanelProps) {
  const {t, locale} = useI18n()
  const date = new Intl.DateTimeFormat(locale, {day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit'})
  const maxFolder = report ? Math.max(0, ...[...report.grew, ...report.shrank].map(f => Math.abs(f.delta))) : 0
  const maxCategory = report ? Math.max(0, ...report.categories.map(c => Math.abs(c.delta))) : 0

  return (
    <section className="rounded-3xl bg-surface ring-1 ring-white/[0.06] px-6 py-5 flex flex-col gap-4 min-w-0">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <h2 className="text-base font-semibold tracking-tight">{t('history.growthTitle')}</h2>
          {report && (
            <p className="text-[11px] text-muted mt-0.5 tabular-nums">
              {t('history.changeRange', {from: date.format(Date.parse(report.from.takenAt)), to: date.format(Date.parse(report.to.takenAt))})}
              {' · '}{t('history.freeDelta', {delta: formatDelta(report.freeDelta, locale)})}
            </p>
          )}
        </div>
        {enough && (
          <Segmented label={t('history.compareLabel')} value={mode} onChange={onMode}
                     options={COMPARE_MODES.map(m => ({value: m, label: t(`history.compare.${m}`)}))}/>
        )}
      </header>

      {!enough ? (
        <div className="flex flex-col items-center text-center gap-3 py-10">
          <span className="size-14 rounded-3xl bg-white/[0.05] text-muted grid place-items-center"><Icon name="history" size={26}/></span>
          <h3 className="text-lg font-semibold tracking-tight">{t('history.emptyTitle')}</h3>
          <p className="text-sm text-text/90">{t('history.empty')}</p>
          <p className="text-xs text-muted max-w-sm leading-relaxed">{t('history.emptyHint')}</p>
          <Button variant="ghost" size="sm" icon="home" onClick={onGoToOverview}>{t('history.goToOverview')}</Button>
        </div>
      ) : error ? (
        <p className="text-sm text-pink py-6">{error}</p>
      ) : !report ? (
        <div className="h-48 rounded-2xl bg-white/[0.04] animate-pulse"/>
      ) : (
        <div className={`grid gap-6 grid-cols-1 lg:grid-cols-[minmax(0,1fr)_300px] transition-opacity ${comparing ? 'opacity-60' : ''}`}>
          <div className="flex flex-col gap-5 min-w-0">
            <FolderList title={t('history.grew')} empty={t('history.noGrowth')} items={report.grew} max={maxFolder} onReveal={onReveal}/>
            <FolderList title={t('history.shrank')} empty={t('history.noShrink')} items={report.shrank} max={maxFolder} onReveal={onReveal}/>
          </div>
          <div className="min-w-0">
            <h3 className="text-xs uppercase tracking-wider text-muted mb-2">{t('history.categoriesTitle')}</h3>
            {report.categories.length === 0 ? (
              <p className="text-xs text-muted">{t('history.noCategories')}</p>
            ) : (
              <ul className="flex flex-col gap-2.5">
                {report.categories.map(c => <CategoryRow key={c.category} c={c} max={maxCategory}/>)}
              </ul>
            )}
          </div>
        </div>
      )}
    </section>
  )

}

function FolderList({title, empty, items, max, onReveal}: {
  title: string, empty: string, items: FolderDelta[], max: number, onReveal: (path: string) => void,
}) {
  const {t, locale} = useI18n()
  return (
    <div className="min-w-0">
      <h3 className="text-xs uppercase tracking-wider text-muted mb-1.5">{title}</h3>
      {items.length === 0 ? (
        <p className="text-xs text-muted">{empty}</p>
      ) : (
        <ul className="flex flex-col">
          {items.slice(0, 12).map(f => (
            <li key={f.path} className="group flex items-center gap-3 py-2 border-b border-white/[0.04] last:border-0 min-w-0">
              <span className="size-8 rounded-xl bg-white/[0.05] grid place-items-center text-muted shrink-0">
                <Icon name="folder" size={15}/>
              </span>
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2 min-w-0">
                  <span className="text-sm truncate" title={f.path}>{f.display}</span>
                  {(f.status === 'appeared' || f.status === 'disappeared') && (
                    <span className="shrink-0 text-[10px] px-1.5 py-0.5 rounded-full bg-white/[0.06] text-muted">
                      {t(`history.status.${f.status}`)}
                    </span>
                  )}
                </div>
                <div className="flex items-center gap-3 mt-1">
                  <div className="w-full max-w-[220px] h-1.5 rounded-full bg-white/5 overflow-hidden">
                    <div className="h-full rounded-full"
                         style={{width: `${Math.max(2, deltaPercent(f.delta, max))}%`, background: f.delta > 0 ? GROW_COLOR : SHRINK_COLOR}}/>
                  </div>
                  <span className="text-[11px] text-muted tabular-nums whitespace-nowrap hidden xl:inline">
                    {t('history.beforeAfter', {before: formatBytes(f.before, locale), after: formatBytes(f.after, locale)})}
                  </span>
                </div>
              </div>
              <span className="text-sm font-medium tabular-nums whitespace-nowrap"
                    style={{color: f.delta > 0 ? GROW_COLOR : SHRINK_COLOR}}>
                {formatDelta(f.delta, locale)}
              </span>
              {f.status !== 'disappeared' && (
                <button onClick={() => onReveal(f.path)} title={t('history.reveal')} aria-label={t('history.reveal')}
                        className="no-drag size-7 rounded-lg grid place-items-center text-muted hover:text-text hover:bg-white/[0.06]
                                   opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity cursor-default">
                  <Icon name="eye" size={14}/>
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function CategoryRow({c, max}: {c: CategoryDelta, max: number}) {
  const {locale, t} = useI18n()
  return (
    <li className="min-w-0">
      <div className="flex items-center gap-2 text-sm min-w-0">
        <span className="size-2 rounded-full shrink-0" style={{background: c.color}}/>
        <span className="flex-1 truncate">{t(`categories.${c.category}.name`)}</span>
        <span className="tabular-nums text-xs font-medium" style={{color: c.delta > 0 ? GROW_COLOR : SHRINK_COLOR}}>
          {formatDelta(c.delta, locale)}
        </span>
      </div>
      <div className="mt-1.5 h-1 rounded-full bg-white/5 overflow-hidden">
        <div className="h-full rounded-full"
             style={{width: `${Math.max(2, deltaPercent(c.delta, max))}%`, background: c.delta > 0 ? GROW_COLOR : SHRINK_COLOR}}/>
      </div>
    </li>
  )
}
