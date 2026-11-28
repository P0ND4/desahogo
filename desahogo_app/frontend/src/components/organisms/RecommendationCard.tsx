import type {Recommendation} from '../../lib/types'
import {formatBytes, formatCount, shortenPath} from '../../lib/format'
import {isTrash, selectedBytes} from '../../lib/recommendations'
import {useI18n} from '../../i18n/I18nProvider'
import {Button} from '../atoms/Button'
import {Checkbox} from '../atoms/Checkbox'
import {Icon} from '../atoms/Icon'
import {IconChip} from '../atoms/IconChip'
import {recommendationLook} from './recommendationLook'

interface RecommendationCardProps {
  rec: Recommendation
  home: string
  expanded: boolean
  selected: ReadonlySet<string>
  /** Another recommendation is running: actions are disabled. */
  busy: boolean
  applying: boolean
  onToggleExpanded: () => void
  onToggleItem: (path: string) => void
  onToggleAll: () => void
  onApply: () => void
}

export function RecommendationBadge({permanent}: { permanent: boolean }) {
  const {t} = useI18n()
  return permanent ? (
    <span className="inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-pink bg-pink/10 px-2 py-0.5 rounded-md">
      <Icon name="alert" size={11}/>{t('recommendations.permanent')}
    </span>
  ) : (
    <span className="inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-blue bg-blue/10 px-2 py-0.5 rounded-md">
      <Icon name="trash" size={11}/>{t('recommendations.toTrash')}
    </span>
  )
}

/** One recommendation: summary row plus an expandable "what will happen" panel. */
export function RecommendationCard(props: RecommendationCardProps) {
  const {rec, home, expanded, selected, busy, applying, onToggleExpanded, onToggleItem, onToggleAll, onApply} = props
  const {t, locale} = useI18n()
  const look = recommendationLook(rec.id)
  const trash = isTrash(rec)
  const bytes = selectedBytes(rec, selected)
  const chosen = rec.items.filter(i => selected.has(i.path)).length
  const allSelected = chosen === rec.items.length
  const date = (ms: number) => new Intl.DateTimeFormat(locale, {dateStyle: 'medium'}).format(ms)

  return (
    <section className={`rounded-3xl ring-1 transition-colors overflow-hidden
      ${expanded ? 'bg-surface ring-white/10' : 'bg-surface/80 ring-white/5'}`}>
      <div className="flex items-center gap-4 px-5 py-4">
        <IconChip icon={look.icon} color={look.color} size="lg"/>
        <button onClick={onToggleExpanded} className="no-drag flex-1 min-w-0 text-left cursor-default">
          <div className="flex items-center gap-2">
            <h3 className="text-[15px] font-semibold tracking-tight truncate">{t(`recommendations.items.${rec.id}.title`)}</h3>
            <RecommendationBadge permanent={rec.permanent}/>
          </div>
          <p className="text-xs text-muted mt-1 leading-snug line-clamp-2">{t(`recommendations.items.${rec.id}.description`)}</p>
        </button>
        <div className="text-right shrink-0 min-w-24 whitespace-nowrap">
          <div className="text-lg font-semibold tabular-nums">{formatBytes(bytes, locale)}</div>
          {trash && (
            <div className="text-[11px] text-muted tabular-nums">
              {t('recommendations.selectedCount', {count: formatCount(chosen, locale), total: formatCount(rec.items.length, locale)})}
            </div>
          )}
        </div>
        <Button variant={rec.permanent ? 'danger' : 'primary'} size="sm" icon={trash ? 'trash' : 'broom'}
                disabled={busy || (trash && chosen === 0)} onClick={onApply} className="min-w-[160px] shrink-0">
          {applying ? t('recommendations.applying') : trash ? t('recommendations.actionTrash') : t('recommendations.actionRun')}
        </Button>
        <button onClick={onToggleExpanded} aria-expanded={expanded} title={t('recommendations.whatHappens')}
                aria-label={t('recommendations.whatHappens')}
                className="no-drag size-8 grid place-items-center rounded-full text-muted hover:text-text hover:bg-white/5 cursor-default">
          <Icon name="chevronDown" size={16} className={`transition-transform ${expanded ? 'rotate-180' : ''}`}/>
        </button>
      </div>

      {expanded && (
        <div className="px-5 pb-5">
          <div className="rounded-2xl bg-white/[0.03] ring-1 ring-white/5 p-4">
            <div className="flex items-center gap-2 text-[11px] uppercase tracking-wider text-muted">
              <Icon name={trash ? 'shield' : 'terminal'} size={13} className={trash ? 'text-blue' : 'text-pink'}/>
              {t('recommendations.whatHappens')}
            </div>
            <p className="text-xs text-muted mt-2">{trash ? t('recommendations.trashIntro') : t('recommendations.commandIntro')}</p>

            {!trash && (
              <pre className="mt-3 rounded-xl bg-black/40 ring-1 ring-white/5 px-3 py-2.5 text-xs font-mono text-text/90
                              whitespace-pre-wrap break-all select-text">
                {rec.commands.map(c => `$ ${c}`).join('\n')}
              </pre>
            )}
            {rec.needsAdmin && <p className="text-xs text-muted mt-2 flex items-center gap-1.5"><Icon name="lock" size={13}/>{t('recommendations.needsAdmin')}</p>}

            {rec.items.length > 0 && (
              <>
                {trash && (
                  <div className="flex items-center justify-between mt-3">
                    <span className="text-xs text-muted tabular-nums">
                      {t('recommendations.selectedCount', {count: formatCount(chosen, locale), total: formatCount(rec.items.length, locale)})}
                    </span>
                    <Button variant="ghost" size="sm" onClick={onToggleAll} disabled={busy}>
                      {allSelected ? t('recommendations.selectNone') : t('recommendations.selectAll')}
                    </Button>
                  </div>
                )}
                <ul className="mt-2 divide-y divide-white/5 max-h-64 overflow-y-auto scrollbar-thin pr-1">
                  {rec.items.map(it => (
                    <li key={it.path} className="flex items-center gap-3 py-2">
                      {trash && <Checkbox checked={selected.has(it.path)} disabled={busy} label={it.name}
                                          onChange={() => onToggleItem(it.path)}/>}
                      <div className="flex-1 min-w-0">
                        <div className="text-sm truncate">{it.name}</div>
                        <div className="text-[11px] text-muted truncate font-mono" title={it.path}>{shortenPath(it.path, home)}</div>
                      </div>
                      {it.modifiedMs > 0 && (
                        <span className="text-[11px] text-muted shrink-0">{t('recommendations.modified', {date: date(it.modifiedMs)})}</span>
                      )}
                      <span className="text-sm tabular-nums shrink-0 w-20 text-right">{formatBytes(it.bytes, locale)}</span>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </div>
        </div>
      )}
    </section>
  )
}
