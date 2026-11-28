import type {Item} from '../../../shared/lib/types'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import type {IconName} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {ItemRow} from './ItemRow'

interface CategoryDetailProps {
  title: string
  description: string
  icon: IconName
  color: string
  bytes: number
  files: number
  items: Item[]
  home: string
  tabs: { id: string; label: string }[]
  activeTab: string
  onTab: (id: string) => void
  onReveal: (path: string) => void
  onTrash: (path: string) => void
  /** Offers "Move to external drive…" on the items it accepts. */
  onMove?: (item: Item) => void
  canMove?: (item: Item) => boolean
}

export function CategoryDetail(props: CategoryDetailProps) {
  const {title, description, icon, color, bytes, files, items, home, tabs, activeTab, onTab, onReveal, onTrash, onMove, canMove} = props
  const {t, locale} = useI18n()
  const max = items[0]?.bytes ?? 0
  const listTotal = items.reduce((s, i) => s + i.bytes, 0)

  return (
    <section className="min-w-0 min-h-0 flex flex-col rounded-3xl bg-surface/80 ring-1 ring-white/5 overflow-hidden">
      <div className="px-6 pt-5 pb-5 border-b border-white/5">
        <div className="flex items-center gap-4">
          <IconChip icon={icon} color={color} size="lg"/>
          <div className="flex-1 min-w-0">
            <h2 className="text-xl font-semibold tracking-tight truncate">{title}</h2>
            <p className="text-sm text-muted mt-0.5 truncate">{description}</p>
          </div>
          <div className="text-right shrink-0">
            <div className="text-2xl font-semibold tabular-nums">{formatBytes(bytes, locale)}</div>
            <div className="text-xs text-muted">{t('results.files', {count: formatCount(files, locale)})}</div>
          </div>
        </div>
        <div className="flex gap-1 mt-4 p-1 rounded-full bg-white/[0.04] w-fit">
          {tabs.map(tab => (
            <button key={tab.id} onClick={() => onTab(tab.id)}
                    className={`no-drag px-3.5 h-7 rounded-full text-xs cursor-default transition-colors
                      ${activeTab === tab.id ? 'bg-white/10 text-text' : 'text-muted hover:text-text'}`}>
              {tab.label}
            </button>
          ))}
        </div>
      </div>
      <div className="flex-1 overflow-y-auto scrollbar-thin p-2">
        {items.length === 0 ? (
          <div className="h-full grid place-items-center text-sm text-muted">{t('results.empty')}</div>
        ) : (
          items.map((it, i) => (
            <ItemRow key={it.path} item={it} rank={i + 1} max={max} listTotal={listTotal} home={home} color={color}
                     onReveal={onReveal} onTrash={onTrash}
                     onMove={onMove && (!canMove || canMove(it)) ? onMove : undefined}/>
          ))
        )}
      </div>
    </section>
  )
}
