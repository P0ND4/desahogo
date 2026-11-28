import type {CategoryUsage} from '../../lib/types'
import {formatBytes, percentOf} from '../../lib/format'
import {Bar} from '../atoms/Bar'

interface CategoryRowProps {
  category: CategoryUsage
  total: number
  selected: boolean
  onSelect: () => void
}

export function CategoryRow({category, total, selected, onSelect}: CategoryRowProps) {
  const pct = percentOf(category.bytes, total)
  return (
    <button
      onClick={onSelect}
      className={`no-drag w-full text-left px-3 py-2.5 rounded-2xl transition-colors cursor-default
        ${selected ? 'bg-surface-2 ring-1 ring-white/10' : 'hover:bg-white/[0.04]'}`}
    >
      <div className="flex items-center gap-3">
        <span className="size-2.5 rounded-full shrink-0" style={{background: category.color}}/>
        <span className="flex-1 truncate text-sm">{category.name}</span>
        {category.reclaimable && category.bytes > 0 && (
          <span className="text-[10px] uppercase tracking-wider text-purple bg-purple/10 px-1.5 py-0.5 rounded-md">
            reclaimable
          </span>
        )}
        <span className="text-sm tabular-nums text-muted w-20 text-right">{formatBytes(category.bytes)}</span>
      </div>
      <div className="mt-2 pl-5.5">
        <Bar percent={pct} color={category.color} height={4}/>
      </div>
    </button>
  )
}
