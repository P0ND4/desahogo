import type {InstalledApp} from '../../../shared/lib/types'
import {APP_SORTS, type AppSort} from '../lib/uninstaller'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {AppRow} from './AppRow'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface AppListPanelProps {
  /** Apps after search and sorting. */
  apps: InstalledApp[]
  /** Every listed app, for the counters. */
  total: number
  totalBytes: number
  loading: boolean
  measuring: boolean
  query: string
  sort: AppSort
  selectedPath: string | null
  onQuery: (q: string) => void
  onSort: (s: AppSort) => void
  onSelect: (path: string) => void
  onReload: () => void
}

/** Searchable, sortable list of installed apps. */
export function AppListPanel(props: AppListPanelProps) {
  const {apps, total, totalBytes, loading, measuring, query, sort, selectedPath, onQuery, onSort, onSelect, onReload} = props
  const {t, locale} = useI18n()
  return (
    <section className="min-h-0 flex flex-col rounded-3xl bg-surface/80 ring-1 ring-white/5 overflow-hidden">
      <header className="px-5 pt-4 pb-3 border-b border-white/5">
        <div className="flex items-center gap-3">
          <div className="flex-1 min-w-0 flex items-center gap-3 text-xs text-muted tabular-nums">
            <span>{t('uninstaller.appsLabel', {count: formatCount(total, locale)})}</span>
            <span className="text-white/15">•</span>
            <span>{measuring ? t('uninstaller.measuring') : t('uninstaller.totalLabel', {size: formatBytes(totalBytes, locale)})}</span>
          </div>
          <Button variant="ghost" size="sm" icon="refresh" disabled={loading} onClick={onReload}>{t('uninstaller.reload')}</Button>
        </div>
        <div className="mt-3 flex items-center gap-3">
          <label className="flex-1 min-w-0 flex items-center gap-2 h-9 px-3 rounded-full bg-white/[0.05] ring-1 ring-white/5
                            focus-within:ring-white/20 text-muted">
            <Icon name="search" size={15} className="shrink-0"/>
            <input value={query} onChange={e => onQuery(e.target.value)} placeholder={t('uninstaller.search')}
                   aria-label={t('uninstaller.search')} spellCheck={false}
                   className="no-drag flex-1 min-w-0 bg-transparent outline-none text-sm text-text placeholder:text-muted"/>
            {query && (
              <button onClick={() => onQuery('')} aria-label={t('uninstaller.clearSearch')}
                      className="no-drag text-muted hover:text-text cursor-default">
                <Icon name="close" size={14}/>
              </button>
            )}
          </label>
          <div role="radiogroup" aria-label={t('uninstaller.sortLabel')}
               className="shrink-0 flex items-center gap-0.5 p-0.5 rounded-full bg-white/[0.05] ring-1 ring-white/5">
            {APP_SORTS.map(s => (
              <button key={s} role="radio" aria-checked={sort === s} onClick={() => onSort(s)}
                      className={`no-drag h-8 px-3 rounded-full text-xs cursor-default transition-colors
                        ${sort === s ? 'bg-surface-2 text-text ring-1 ring-white/10' : 'text-muted hover:text-text'}`}>
                {t(`uninstaller.sort.${s}`)}
              </button>
            ))}
          </div>
        </div>
      </header>

      <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin px-2 py-2">
        {loading ? (
          <ul className="flex flex-col gap-1">
            {Array.from({length: 7}).map((_, i) => (
              <li key={i} className="h-[60px] rounded-2xl bg-white/[0.03] animate-pulse"/>
            ))}
          </ul>
        ) : total === 0 ? (
          <div className="h-full flex flex-col items-center justify-center text-center gap-2 px-6 py-16">
            <span className="size-14 rounded-3xl bg-[#34A853]/12 text-[#34A853] grid place-items-center">
              <Icon name="check" size={26} strokeWidth={2.4}/>
            </span>
            <h2 className="text-lg font-semibold mt-2">{t('uninstaller.empty')}</h2>
            <p className="text-xs text-muted max-w-xs">{t('uninstaller.emptyBody')}</p>
          </div>
        ) : apps.length === 0 ? (
          <p className="text-sm text-muted text-center py-16 px-6">{t('uninstaller.noMatches', {query: query.trim()})}</p>
        ) : (
          <ul className="flex flex-col gap-0.5">
            {apps.map(a => <AppRow key={a.path} app={a} selected={a.path === selectedPath} onSelect={() => onSelect(a.path)}/>)}
          </ul>
        )}
      </div>
    </section>
  )
}
