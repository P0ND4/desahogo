import {formatBytes} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface RecommendationsHeaderProps {
  totalBytes: number
  analyzedAtMs: number | null
  loading: boolean
  /** A background refresh is running; the list stays on screen. */
  refreshing?: boolean
  onRefresh: () => void
}

/** Total reclaimable space and the refresh action. */
export function RecommendationsHeader({totalBytes, analyzedAtMs, loading, refreshing = false, onRefresh}: RecommendationsHeaderProps) {
  const {t, locale} = useI18n()
  const time = analyzedAtMs ? new Intl.DateTimeFormat(locale, {timeStyle: 'short'}).format(analyzedAtMs) : null
  return (
    <section className="relative overflow-hidden rounded-3xl gradient-border px-6 py-5 flex flex-col min-w-0">
      <div className="pointer-events-none absolute -right-16 -top-16 size-56 rounded-full
                      bg-[radial-gradient(closest-side,rgba(155,114,203,0.35),transparent)]"/>
      <div className="flex items-center gap-2 text-xs uppercase tracking-wider text-muted">
        <Icon name="sparkles" size={14} className="text-purple"/>
        {t('recommendations.reclaimTitle')}
      </div>
      {loading ? (
        <div className="h-10 w-48 mt-2 rounded-xl bg-white/[0.06] animate-pulse"/>
      ) : (
        <div className="text-4xl font-semibold tracking-tight gradient-text mt-2 tabular-nums">{formatBytes(totalBytes, locale)}</div>
      )}
      <p className="text-xs text-muted mt-2 leading-relaxed max-w-md">
        {loading ? t('recommendations.analyzingHint') : t('recommendations.reclaimBody')}
      </p>
      <div className="flex-1 min-h-4"/>
      <div className="flex items-center gap-3">
        <Button variant="secondary" size="sm" icon="refresh" disabled={loading || refreshing} onClick={onRefresh}
                className={refreshing ? '[&_svg]:animate-spin' : ''}>
          {loading ? t('recommendations.analyzing') : refreshing ? t('recommendations.refreshing') : t('recommendations.refresh')}
        </Button>
        {time && !loading && !refreshing && <span className="text-[11px] text-muted">{t('recommendations.analyzedAt', {time})}</span>}
      </div>
    </section>
  )
}
