import type {Recommendation} from '../../../shared/lib/types'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {parseSnapshotDate} from '../../../shared/lib/recommendations'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {RecommendationBadge} from './RecommendationCard'
import {recommendationLook} from '../lib/recommendationLook'

interface TimeMachineCardProps {
  rec: Recommendation
  busy: boolean
  applying: boolean
  onDelete: () => void
}

/** Purgeable space and local Time Machine snapshots. */
export function TimeMachineCard({rec, busy, applying, onDelete}: TimeMachineCardProps) {
  const {t, locale} = useI18n()
  const look = recommendationLook(rec.id)
  const fmt = new Intl.DateTimeFormat(locale, {dateStyle: 'medium', timeStyle: 'short'})
  const has = rec.snapshots.length > 0

  return (
    <section className="rounded-3xl bg-surface/80 ring-1 ring-white/5 px-6 py-5 flex flex-col gap-3 min-w-0">
      <div className="flex items-start gap-3">
        <IconChip icon={look.icon} color={look.color}/>
        <div className="flex-1 min-w-0">
          <h2 className="text-xs uppercase tracking-wider text-muted">{t('recommendations.timeMachine.title')}</h2>
          <div className="text-3xl font-semibold tracking-tight tabular-nums mt-0.5">{formatBytes(rec.purgeableBytes, locale)}</div>
        </div>
        {has && <RecommendationBadge permanent/>}
      </div>
      <p className="text-xs text-muted leading-relaxed">{t('recommendations.timeMachine.body')}</p>
      {has ? (
        <>
          <div className="text-[11px] uppercase tracking-wider text-muted">
            {t('recommendations.timeMachine.snapshots')} · {formatCount(rec.snapshots.length, locale)}
          </div>
          <ul className="flex flex-wrap gap-1.5">
            {rec.snapshots.map(s => {
              const d = parseSnapshotDate(s)
              return (
                <li key={s} title={s} className="text-xs tabular-nums bg-white/[0.05] ring-1 ring-white/5 rounded-lg px-2 py-1">
                  {d ? fmt.format(d) : s}
                </li>
              )
            })}
          </ul>
          <div className="flex-1"/>
          <Button variant="danger" size="sm" icon="trash" disabled={busy} onClick={onDelete} className="self-start">
            {applying ? t('recommendations.applying') : t('recommendations.timeMachine.delete')}
          </Button>
        </>
      ) : (
        <p className="text-xs text-text/80 flex items-start gap-2 bg-white/[0.04] rounded-xl px-3 py-2">
          <Icon name="check" size={14} className="text-[#34A853] shrink-0 mt-0.5"/>
          {t('recommendations.timeMachine.noSnapshots')}
        </p>
      )}
    </section>
  )
}
