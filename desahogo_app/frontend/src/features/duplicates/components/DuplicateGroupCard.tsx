import type {DuplicateGroup} from '../../../shared/lib/types'
import {fileKind, splitPath} from '../lib/duplicates'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Checkbox} from '../../../shared/components/atoms/Checkbox'
import {categoryIcon, Icon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'

interface DuplicateGroupCardProps {
  group: DuplicateGroup
  home: string
  expanded: boolean
  selected: ReadonlySet<string>
  busy: boolean
  onToggleExpanded: () => void
  onToggle: (path: string) => void
  onReveal: (path: string) => void
}

const KIND_COLORS: Record<string, string> = {
  videos: '#1E8E3E', photos: '#34A853', audio: '#24C1E0', archives: '#C58AF9', documents: '#8AB4F8', other: '#9AA0A6',
}

/** One set of identical files: summary row plus the list of copies to choose from. */
export function DuplicateGroupCard(props: DuplicateGroupCardProps) {
  const {group, home, expanded, selected, busy, onToggleExpanded, onToggle, onReveal} = props
  const {t, locale} = useI18n()
  const kind = fileKind(group.files[0].path)
  const chosen = group.files.filter(f => selected.has(f.path)).length
  const kept = group.files.length - chosen
  const date = (ms: number) => new Intl.DateTimeFormat(locale, {dateStyle: 'medium'}).format(ms)
  const {name} = splitPath(group.files.find(f => !selected.has(f.path))?.path ?? group.files[0].path)

  return (
    <section className={`rounded-3xl ring-1 transition-colors overflow-hidden
      ${expanded ? 'bg-surface ring-white/10' : 'bg-surface/80 ring-white/5'}`}>
      <button onClick={onToggleExpanded} aria-expanded={expanded}
              className="no-drag w-full flex items-center gap-4 px-5 py-3.5 text-left cursor-default">
        <IconChip icon={categoryIcon(kind)} color={KIND_COLORS[kind]} size="md"/>
        <div className="flex-1 min-w-0">
          <h3 className="text-sm font-semibold truncate" title={name}>{name}</h3>
          <p className="text-[11px] text-muted mt-0.5 tabular-nums">
            {t('duplicates.copies', {count: formatCount(group.files.length, locale)})} · {t('duplicates.eachSize', {size: formatBytes(group.bytes, locale)})}
            {chosen > 0 && <> · <span className="text-text/80">{t('duplicates.groupSelected', {count: formatCount(chosen, locale)})}</span></>}
          </p>
        </div>
        {group.cloned && <CloneBadge/>}
        <div className="text-right shrink-0 whitespace-nowrap">
          <div className="text-base font-semibold tabular-nums">{formatBytes(group.wastedBytes, locale)}</div>
          <div className="text-[11px] text-muted">{t('duplicates.extraLabel')}</div>
        </div>
        <span className="size-8 grid place-items-center rounded-full text-muted">
          <Icon name="chevronDown" size={16} className={`transition-transform ${expanded ? 'rotate-180' : ''}`}/>
        </span>
      </button>

      {expanded && (
        <ul className="mx-5 mb-4 rounded-2xl bg-white/[0.03] ring-1 ring-white/5 divide-y divide-white/5">
          {group.files.map(f => {
            const isSelected = selected.has(f.path)
            const isLast = !isSelected && kept === 1
            const {name: fileName, folder} = splitPath(f.path)
            return (
              <li key={f.path} className="flex items-center gap-3 px-4 py-2.5">
                <span title={isLast ? t('duplicates.lastCopyHint') : undefined}>
                  <Checkbox checked={isSelected} disabled={busy || isLast} label={fileName} onChange={() => onToggle(f.path)}/>
                </span>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 min-w-0">
                    <span className={`text-sm truncate ${isSelected ? 'text-muted line-through decoration-white/20' : ''}`}>{fileName}</span>
                    {!isSelected && (
                      <span className="shrink-0 inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-[#34A853] bg-[#34A853]/10 px-2 py-0.5 rounded-md">
                        <Icon name="check" size={10} strokeWidth={3}/>{t('duplicates.keep')}
                      </span>
                    )}
                    {f.cloned && <CloneBadge/>}
                  </div>
                  <div className="text-[11px] text-muted truncate font-mono" title={f.path}>{shortenPath(folder, home)}</div>
                </div>
                <span className="text-[11px] text-muted shrink-0 whitespace-nowrap">{t('duplicates.modified', {date: date(f.modifiedMs)})}</span>
                <span className="text-sm tabular-nums shrink-0 w-20 text-right">{formatBytes(f.bytes, locale)}</span>
                <button onClick={() => onReveal(f.path)} title={t('duplicates.showInFinder')} aria-label={t('duplicates.showInFinder')}
                        className="no-drag size-7 grid place-items-center rounded-full text-muted hover:text-text hover:bg-white/5 cursor-default shrink-0">
                  <Icon name="folder" size={14}/>
                </button>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}

function CloneBadge() {
  const {t} = useI18n()
  return (
    <span title={t('duplicates.cloneHint')}
          className="shrink-0 inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-blue bg-blue/10 px-2 py-0.5 rounded-md">
      <Icon name="layers" size={10}/>{t('duplicates.clone')}
    </span>
  )
}
