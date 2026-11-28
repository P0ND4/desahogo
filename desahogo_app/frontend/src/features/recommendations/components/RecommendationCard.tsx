import type {Recommendation, RecommendationItem} from '../../../shared/lib/types'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {groupItems, isSelectable, isTrash, selectedBytes, selectedCommands} from '../../../shared/lib/recommendations'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Checkbox} from '../../../shared/components/atoms/Checkbox'
import {Icon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {recommendationLook} from '../lib/recommendationLook'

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
  const selectable = isSelectable(rec)
  const bytes = selectedBytes(rec, selected)
  const commands = selectedCommands(rec, selected)
  const groups = groupItems(rec.items)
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
          {selectable && chosen === 0 ? (
            <div className="text-lg font-semibold tabular-nums text-muted">{t('recommendations.upTo', {size: formatBytes(rec.bytes, locale)})}</div>
          ) : (
            <div className="text-lg font-semibold tabular-nums">{formatBytes(bytes, locale)}</div>
          )}
          {selectable && (
            <div className="text-[11px] text-muted tabular-nums">
              {t('recommendations.selectedCount', {count: formatCount(chosen, locale), total: formatCount(rec.items.length, locale)})}
            </div>
          )}
        </div>
        <Button variant={rec.permanent ? 'danger' : 'primary'} size="sm" icon={trash ? 'trash' : 'broom'}
                disabled={busy || (selectable && chosen === 0)} onClick={onApply} className="min-w-[160px] shrink-0">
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

            {!trash && commands.length > 0 && (
              <pre className="mt-3 rounded-xl bg-black/40 ring-1 ring-white/5 px-3 py-2.5 text-xs font-mono text-text/90
                              whitespace-pre-wrap break-all select-text max-h-40 overflow-y-auto scrollbar-thin">
                {commands.map(c => `$ ${c}`).join('\n')}
              </pre>
            )}
            {rec.needsAdmin && <p className="text-xs text-muted mt-2 flex items-center gap-1.5"><Icon name="lock" size={13}/>{t('recommendations.needsAdmin')}</p>}

            {rec.items.length > 0 && (
              <>
                {selectable && (
                  <div className="flex items-center justify-between mt-3">
                    <span className="text-xs text-muted tabular-nums">
                      {t('recommendations.selectedCount', {count: formatCount(chosen, locale), total: formatCount(rec.items.length, locale)})}
                    </span>
                    <Button variant="ghost" size="sm" onClick={onToggleAll} disabled={busy}>
                      {allSelected ? t('recommendations.selectNone') : t('recommendations.selectAll')}
                    </Button>
                  </div>
                )}
                <ul className="mt-2 max-h-72 overflow-y-auto scrollbar-thin pr-1">
                  {groups.map(g => (
                    <li key={g.group || '-'} className={g.group ? 'mt-2 first:mt-0' : ''}>
                      {g.group && (
                        <div className="flex items-center gap-2 pt-1 pb-1.5 border-b border-white/5">
                          <Icon name={isProject(g.group) ? 'folder' : 'package'} size={13} className="text-muted shrink-0"/>
                          <span className="text-xs font-medium truncate">{isProject(g.group) ? baseName(g.group) : g.group}</span>
                          {isProject(g.group) && (
                            <span className="text-[11px] text-muted font-mono truncate min-w-0" title={g.group}>{shortenPath(g.group, home)}</span>
                          )}
                          <span className="flex-1"/>
                          {isProject(g.group) && (g.items[0].lastUsedMs ?? 0) > 0 && (
                            <span className="text-[11px] text-muted shrink-0">
                              {t('recommendations.untouchedSince', {date: date(g.items[0].lastUsedMs!)})}
                            </span>
                          )}
                          <span className="text-[11px] text-muted tabular-nums shrink-0 w-20 text-right">{formatBytes(g.bytes, locale)}</span>
                        </div>
                      )}
                      <ul className="divide-y divide-white/5">
                        {g.items.map(it => (
                          <ItemRow key={it.path} it={it} home={home} selectable={selectable} busy={busy}
                                   checked={selected.has(it.path)} onToggle={() => onToggleItem(it.path)}
                                   date={isProject(it.group ?? '') ? null : itemDate(it)}/>
                        ))}
                      </ul>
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

const isProject = (group: string) => group.startsWith('/')
const baseName = (path: string) => path.split('/').filter(Boolean).pop() ?? path

/** The date worth showing for an item: when it was last used, else when it changed. */
function itemDate(it: RecommendationItem): { kind: 'lastUsed' | 'modified'; ms: number } | null {
  if ((it.lastUsedMs ?? 0) > 0) return {kind: 'lastUsed', ms: it.lastUsedMs!}
  if (it.modifiedMs > 0) return {kind: 'modified', ms: it.modifiedMs}
  return null
}

interface ItemRowProps {
  it: RecommendationItem
  home: string
  selectable: boolean
  busy: boolean
  checked: boolean
  date: ReturnType<typeof itemDate>
  onToggle: () => void
}

function ItemRow({it, home, selectable, busy, checked, date, onToggle}: ItemRowProps) {
  const {t, locale} = useI18n()
  const fmt = (ms: number) => new Intl.DateTimeFormat(locale, {dateStyle: 'medium'}).format(ms)
  return (
    <li className="flex items-center gap-3 py-2">
      {selectable && <Checkbox checked={checked} disabled={busy} label={it.name} onChange={onToggle}/>}
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2 min-w-0">
          <span className="text-sm truncate">{it.name}</span>
          {it.note && (
            <span className="text-[10px] text-muted bg-white/5 px-1.5 py-0.5 rounded-md shrink-0 whitespace-nowrap">
              {t(`recommendations.notes.${it.note}`)}
            </span>
          )}
        </div>
        <div className="text-[11px] text-muted truncate font-mono" title={it.command || it.path}>
          {it.command || shortenPath(it.path, home)}
        </div>
      </div>
      {date && (
        <span className="text-[11px] text-muted shrink-0">
          {t(date.kind === 'lastUsed' ? 'recommendations.lastUsed' : 'recommendations.modified', {date: fmt(date.ms)})}
        </span>
      )}
      <span className="text-sm tabular-nums shrink-0 w-20 text-right">{formatBytes(it.bytes, locale)}</span>
    </li>
  )
}
