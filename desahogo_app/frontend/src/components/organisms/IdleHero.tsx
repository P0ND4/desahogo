import type {Overview} from '../../lib/types'
import {formatBytes} from '../../lib/format'
import {Button} from '../atoms/Button'
import {StorageRing} from './StorageRing'

interface IdleHeroProps {
  overview: Overview | null
  error: string | null
  onScan: () => void
}

export function IdleHero({overview, error, onScan}: IdleHeroProps) {
  const total = overview?.diskTotal ?? 0
  const free = overview?.diskFree ?? 0
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-8 pb-10">
      <StorageRing total={total} segments={[{key: 'used', color: 'url(#ring-g)', bytes: total - free}]}>
        <div>
          <div className="text-4xl font-semibold tabular-nums">{formatBytes(free)}</div>
          <div className="text-sm text-muted mt-1">available of {formatBytes(total)}</div>
        </div>
      </StorageRing>
      <div className="text-center max-w-md">
        <h1 className="text-3xl font-semibold tracking-tight">
          Give your Mac <span className="gradient-text">room to breathe</span>
        </h1>
        <p className="text-muted mt-3 text-sm leading-relaxed">
          Desahogo scans every file on your disk, sorts it into categories and shows exactly
          what is eating your space. Nothing is deleted without you seeing it first.
        </p>
      </div>
      <Button variant="primary" size="lg" icon="search" onClick={onScan}>Scan my Mac</Button>
      {error && <p className="text-pink text-sm">{error}</p>}
    </div>
  )
}
