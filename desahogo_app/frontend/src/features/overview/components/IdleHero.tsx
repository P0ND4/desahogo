import type {Overview} from '../../../shared/lib/types'
import {formatBytes} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {StorageRing} from './StorageRing'

interface IdleHeroProps {
  overview: Overview | null
  error: string | null
  onScan: () => void
}

export function IdleHero({overview, error, onScan}: IdleHeroProps) {
  const {t, locale} = useI18n()
  const total = overview?.diskTotal ?? 0
  const free = overview?.diskFree ?? 0
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-8 pb-10">
      <StorageRing total={total} segments={[{key: 'used', color: 'url(#ring-g)', bytes: total - free}]}>
        <div>
          <div className="text-4xl font-semibold tabular-nums">{formatBytes(free, locale)}</div>
          <div className="text-sm text-muted mt-1">{t('idle.available', {total: formatBytes(total, locale)})}</div>
        </div>
      </StorageRing>
      <div className="text-center max-w-md">
        <h1 className="text-3xl font-semibold tracking-tight">
          {t('idle.titleStart')} <span className="gradient-text">{t('idle.titleAccent')}</span>
        </h1>
        <p className="text-muted mt-3 text-sm leading-relaxed">{t('idle.description')}</p>
      </div>
      <Button variant="primary" size="lg" icon="search" onClick={onScan}>{t('idle.scan')}</Button>
      {error && <p className="text-pink text-sm">{error}</p>}
    </div>
  )
}
