import type {SpaceFolder, SpaceItem} from '../../../shared/lib/types'
import {isTrashable, shareOfParent} from '../lib/spacemap'
import {itemKey} from '../lib/spacemapKeys'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon} from '../../../shared/components/atoms/Icon'
import {SpaceItemRow} from './SpaceItemRow'

interface SpaceMapPanelProps {
  folder: SpaceFolder
  folderLabel: string
  home: string
  labelOf: (item: SpaceItem) => string
  highlighted: string | null
  selected: string | null
  onHover: (key: string | null) => void
  onOpen: (item: SpaceItem) => void
  onSelect: (item: SpaceItem) => void
  onReveal: (path: string) => void
  onTrash: (item: SpaceItem) => void
  /** Offers "Move to external drive…" on the items it accepts. */
  onMove?: (item: SpaceItem) => void
  canMove?: (item: SpaceItem) => boolean
}

/** The current folder's largest children as a list, mirroring the map. */
export function SpaceMapPanel(p: SpaceMapPanelProps) {
  const {t, locale} = useI18n()
  const max = p.folder.children[0]?.bytes ?? 0
  return (
    <section className="min-h-0 flex flex-col rounded-3xl bg-surface ring-1 ring-white/5 overflow-hidden">
      <header className="px-5 pt-4 pb-3 border-b border-white/5">
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-base font-semibold truncate" title={p.folder.path}>{p.folderLabel}</h2>
          <button onClick={() => p.onReveal(p.folder.path)} title={t('results.showInFinder')} aria-label={t('results.showInFinder')}
                  className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-text hover:bg-white/10 cursor-default shrink-0">
            <Icon name="eye" size={16}/>
          </button>
        </div>
        <p className="text-xs text-muted truncate">{shortenPath(p.folder.path, p.home)}</p>
        <div className="mt-2 flex items-baseline gap-3 tabular-nums">
          <span className="text-2xl font-semibold tracking-tight">{formatBytes(p.folder.bytes, locale)}</span>
          <span className="text-xs text-muted">{t('spaceMap.filesCount', {count: formatCount(p.folder.files, locale)})}</span>
        </div>
      </header>
      <h3 className="px-5 pt-3 pb-1 text-[11px] uppercase tracking-wider text-muted">{t('spaceMap.listTitle')}</h3>
      <ul className="flex-1 min-h-0 overflow-y-auto scrollbar-thin px-2 pb-3">
        {p.folder.children.map(item => {
          const key = itemKey(item)
          return (
            <SpaceItemRow key={key} item={item} label={p.labelOf(item)} max={max} share={shareOfParent(item, p.folder)}
                          highlighted={p.highlighted === key} selected={p.selected === key} canTrash={isTrashable(item)}
                          onHover={on => p.onHover(on ? key : null)}
                          onClick={() => (item.kind === 'folder' ? p.onOpen(item) : p.onSelect(item))}
                          onReveal={() => p.onReveal(item.path)} onTrash={() => p.onTrash(item)}
                          onMove={p.onMove && (!p.canMove || p.canMove(item)) ? () => p.onMove?.(item) : undefined}/>
          )
        })}
      </ul>
    </section>
  )
}
