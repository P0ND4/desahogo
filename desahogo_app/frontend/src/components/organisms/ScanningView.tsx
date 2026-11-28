import type {ScanProgress} from '../../lib/types'
import {formatBytes, formatCount, shortenPath} from '../../lib/format'
import {Button} from '../atoms/Button'
import {StorageRing} from './StorageRing'

interface ScanningViewProps {
  progress: ScanProgress | null
  home: string
  onCancel: () => void
}

export function ScanningView({progress, home, onCancel}: ScanningViewProps) {
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-8 pb-10">
      <StorageRing total={1} segments={[]} spinning>
        <div>
          <div className="text-4xl font-semibold tabular-nums">{formatBytes(progress?.bytes ?? 0)}</div>
          <div className="text-sm text-muted mt-1">{formatCount(progress?.files ?? 0)} files</div>
        </div>
      </StorageRing>
      <div className="text-center w-[520px]">
        <h2 className="text-2xl font-semibold tracking-tight">Scanning <span className="gradient-text">everything</span>…</h2>
        <p className="text-xs text-muted mt-3 truncate h-4">
          {progress?.currentPath ? shortenPath(progress.currentPath, home) : 'Starting…'}
        </p>
        <div className="mt-5 h-1 rounded-full shimmer opacity-80"/>
      </div>
      <Button variant="ghost" size="sm" onClick={onCancel}>Cancel</Button>
    </div>
  )
}
