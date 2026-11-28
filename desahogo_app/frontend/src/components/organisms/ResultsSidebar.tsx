import type {CategoryUsage} from '../../lib/types'
import {formatBytes, formatCount, formatDuration} from '../../lib/format'
import {CategoryRow} from '../molecules/CategoryRow'
import {Stat} from '../molecules/Stat'
import {StorageRing} from './StorageRing'

interface ResultsSidebarProps {
  categories: CategoryUsage[]
  diskTotal: number
  diskFree: number
  scannedBytes: number
  files: number
  durationMs: number
  unreadable: number
  selectedId: string | null
  onSelect: (id: string) => void
}

export function ResultsSidebar(props: ResultsSidebarProps) {
  const {categories, diskTotal, diskFree, scannedBytes, files, durationMs, unreadable, selectedId, onSelect} = props
  const visible = categories.filter(c => c.bytes > 0)
  const reclaimable = categories.filter(c => c.reclaimable).reduce((s, c) => s + c.bytes, 0)
  const ringTotal = Math.max(diskTotal, scannedBytes + diskFree)

  return (
    <aside className="w-[360px] shrink-0 flex flex-col rounded-3xl bg-surface/80 ring-1 ring-white/5 overflow-hidden">
      <div className="flex flex-col items-center pt-6 pb-4 px-5">
        <StorageRing size={210} total={ringTotal}
                     segments={visible.map(c => ({key: c.id, color: c.color, bytes: c.bytes}))}>
          <div>
            <div className="text-3xl font-semibold tabular-nums">{formatBytes(diskFree)}</div>
            <div className="text-xs text-muted mt-1">available of {formatBytes(diskTotal)}</div>
          </div>
        </StorageRing>
        <div className="mt-4 text-sm text-center">
          <span className="gradient-text font-semibold">{formatBytes(reclaimable)}</span>
          <span className="text-muted"> could be reclaimed</span>
        </div>
        <div className="flex gap-2 w-full mt-4">
          <Stat label="Files" value={formatCount(files)}/>
          <Stat label="Time" value={formatDuration(durationMs)}/>
          <Stat label="Hidden" value={formatCount(unreadable)}/>
        </div>
      </div>
      <div className="flex-1 overflow-y-auto scrollbar-thin px-2 pb-3 space-y-0.5">
        {visible.map(c => (
          <CategoryRow key={c.id} category={c} total={scannedBytes} selected={c.id === selectedId}
                       onSelect={() => onSelect(c.id)}/>
        ))}
      </div>
    </aside>
  )
}
