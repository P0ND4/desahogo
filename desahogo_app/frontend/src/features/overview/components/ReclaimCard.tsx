import {formatBytes} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface ReclaimCardProps {
  bytes: number
  onQuickClean: () => void
  onReview: () => void
}

export function ReclaimCard({bytes, onQuickClean, onReview}: ReclaimCardProps) {
  const {t, locale} = useI18n()
  return (
    <section className="relative overflow-hidden rounded-3xl gradient-border px-6 py-5 flex flex-col">
      <div className="pointer-events-none absolute -right-16 -top-16 size-56 rounded-full
                      bg-[radial-gradient(closest-side,rgba(155,114,203,0.35),transparent)]"/>
      <div className="flex items-center gap-2 text-xs uppercase tracking-wider text-muted">
        <Icon name="sparkles" size={14} className="text-purple"/>
        {t('results.reclaimTitle')}
      </div>
      <div className="text-4xl font-semibold tracking-tight gradient-text mt-2 tabular-nums">{formatBytes(bytes, locale)}</div>
      <p className="text-xs text-muted mt-2 leading-relaxed">{t('results.reclaimBody')}</p>
      <div className="flex-1 min-h-4"/>
      <div className="flex gap-2">
        <Button variant="primary" icon="broom" onClick={onQuickClean} className="flex-1">{t('results.reclaimCta')}</Button>
        <Button variant="secondary" onClick={onReview}>{t('results.reclaimReview')}</Button>
      </div>
    </section>
  )
}
