import {useCallback} from 'react'
import {errorMessage} from '../../../shared/lib/backend'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {groupRecommendations, isTrash} from '../../../shared/lib/recommendations'
import type {Recommendation} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useRecommendations} from '../hooks/useRecommendations'
import {RecommendationsHeader} from '../components/RecommendationsHeader'
import {RecommendationCard} from '../components/RecommendationCard'
import {TimeMachineCard} from '../components/TimeMachineCard'
import {UnavailableRecommendations} from '../components/UnavailableRecommendations'
import {RecommendationConfirmDialog} from '../components/RecommendationConfirmDialog'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

interface RecommendationsContainerProps {
  home: string
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
  /** Called after an action frees space (e.g. to refresh disk usage). */
  onChanged: () => void
}

/** Recommendations section: analysis, cards, confirmation of permanent actions and results. */
export function RecommendationsContainer({home, notify, describeError, onChanged}: RecommendationsContainerProps) {
  const {t, locale} = useI18n()
  const r = useRecommendations()
  const groups = groupRecommendations(r.report?.recommendations ?? [])
  const loading = r.status === 'loading'
  const busy = r.applying !== null

  const run = useCallback(async (rec: Recommendation) => {
    try {
      const res = await r.apply(rec)
      onChanged()
      const size = formatBytes(res.freedBytes, locale)
      if (res.failures.length > 0) notify('error', t('recommendations.partialToast', {count: formatCount(res.failures.length, locale)}))
      else notify('success', isTrash(rec) ? t('recommendations.trashedToast', {size}) : t('recommendations.freedToast', {size}))
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [r, onChanged, notify, describeError, t, locale])

  /** Permanent actions always go through the confirmation dialog first. */
  const request = (rec: Recommendation) => (rec.permanent ? r.confirm(rec.id) : void run(rec))
  const confirming = r.report?.recommendations.find(x => x.id === r.confirming && x.available && x.actionable) ?? null

  return (
    <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin pl-1 pr-6 pb-6 pt-1">
      <div className={`grid gap-4 ${groups.timeMachine || loading ? 'grid-cols-[minmax(0,1fr)_360px] xl:grid-cols-[minmax(0,1fr)_420px]' : ''}`}>
        <RecommendationsHeader totalBytes={r.report?.totalBytes ?? 0} analyzedAtMs={r.report?.analyzedAtMs ?? null}
                               loading={loading} refreshing={r.refreshing} onRefresh={() => void r.analyze(true)}/>
        {loading ? (
          <div className="rounded-3xl bg-white/[0.04] animate-pulse min-h-[180px]"/>
        ) : groups.timeMachine && (
          <TimeMachineCard rec={groups.timeMachine} busy={busy} applying={r.applying === groups.timeMachine.id}
                           onDelete={() => request(groups.timeMachine!)}/>
        )}
      </div>

      <div className="mt-4 flex flex-col gap-3">
        {loading && Array.from({length: 4}).map((_, i) => (
          <div key={i} className="h-[84px] rounded-3xl bg-white/[0.04] animate-pulse"/>
        ))}
        {r.status === 'error' && (
          <p className="text-sm text-pink px-1">{t('recommendations.loadError')}{r.error ? ` · ${r.error}` : ''}</p>
        )}
        {r.status === 'ready' && groups.actionable.length === 0 && (
          <p className="text-sm text-muted px-1 py-6 text-center">{t('recommendations.allClean')}</p>
        )}
        {!loading && groups.actionable.map(rec => (
          <RecommendationCard key={rec.id} rec={rec} home={home} expanded={r.expanded.has(rec.id)}
                              selected={r.selected[rec.id] ?? new Set()} busy={busy} applying={r.applying === rec.id}
                              onToggleExpanded={() => r.toggleExpanded(rec.id)}
                              onToggleItem={path => r.toggleItem(rec.id, path)}
                              onToggleAll={() => r.toggleAll(rec)} onApply={() => request(rec)}/>
        ))}
        {!loading && <UnavailableRecommendations recs={groups.unavailable}/>}
      </div>

      {confirming && (
        <RecommendationConfirmDialog rec={confirming} selected={r.selected[confirming.id] ?? new Set()}
                                     onCancel={r.cancelConfirm} onConfirm={() => void run(confirming)}/>
      )}
    </div>
  )
}
