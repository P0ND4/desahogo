import type {ScanProgress} from '../../lib/types'
import {formatBytes, formatCount, shortenPath} from '../../lib/format'
import {useI18n} from '../../i18n/I18nProvider'
import {Button} from '../atoms/Button'
import {StorageRing} from './StorageRing'

interface ScanningViewProps {
  progress: ScanProgress | null
  home: string
  onCancel: () => void
}

export function ScanningView({progress, home, onCancel}: ScanningViewProps) {
  const {t, locale} = useI18n()
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-8 pb-10">
      <StorageRing total={1} segments={[]} spinning>
        <div>
          <div className="text-4xl font-semibold tabular-nums">{formatBytes(progress?.bytes ?? 0, locale)}</div>
          <div className="text-sm text-muted mt-1">{t('scan.files', {count: formatCount(progress?.files ?? 0, locale)})}</div>
        </div>
      </StorageRing>
      <div className="text-center w-[520px] max-w-[80vw]">
        <h2 className="text-2xl font-semibold tracking-tight">
          {t('scan.titleStart')} <span className="gradient-text">{t('scan.titleAccent')}</span>
        </h2>
        <p className="text-xs text-muted mt-3 truncate h-4">
          {progress?.currentPath ? shortenPath(progress.currentPath, home) : t('scan.starting')}
        </p>
        <div className="mt-5 h-1 rounded-full shimmer opacity-80"/>
      </div>
      <Button variant="ghost" size="sm" onClick={onCancel}>{t('scan.cancel')}</Button>
    </div>
  )
}
