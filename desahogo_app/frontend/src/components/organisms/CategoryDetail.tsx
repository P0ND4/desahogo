import type {Item} from '../../lib/types'
import {formatBytes, formatCount} from '../../lib/format'
import {ItemRow} from '../molecules/ItemRow'

interface CategoryDetailProps {
  title: string
  description: string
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
}

export function CategoryDetail(props: CategoryDetailProps) {
  const {title, description, color, bytes, files, items, home, tabs, activeTab, onTab, onReveal, onTrash} = props
  const max = items[0]?.bytes ?? 0

  return (
    <section className="flex-1 min-w-0 flex flex-col rounded-3xl bg-surface/80 ring-1 ring-white/5 overflow-hidden">
      <div className="px-6 pt-5 pb-4 border-b border-white/5">
        <div className="flex gap-1 mb-4">
          {tabs.map(t => (
            <button key={t.id} onClick={() => onTab(t.id)}
                    className={`no-drag px-3 h-7 rounded-full text-xs cursor-default transition-colors
                      ${activeTab === t.id ? 'bg-white/10 text-text' : 'text-muted hover:text-text'}`}>
              {t.label}
            </button>
          ))}
        </div>
        <div className="flex items-end gap-4">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2.5">
              <span className="size-3 rounded-full" style={{background: color}}/>
              <h2 className="text-xl font-semibold tracking-tight">{title}</h2>
            </div>
            <p className="text-sm text-muted mt-1">{description}</p>
          </div>
          <div className="text-right">
            <div className="text-2xl font-semibold tabular-nums">{formatBytes(bytes)}</div>
            <div className="text-xs text-muted">{formatCount(files)} files</div>
          </div>
        </div>
      </div>
      <div className="flex-1 overflow-y-auto scrollbar-thin p-3">
        {items.length === 0 ? (
          <div className="h-full grid place-items-center text-sm text-muted">Nothing here. Nice and clean ✨</div>
        ) : (
          items.map(it => (
            <ItemRow key={it.path} item={it} max={max} home={home} color={color} onReveal={onReveal} onTrash={onTrash}/>
          ))
        )}
      </div>
    </section>
  )
}
