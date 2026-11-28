import {useState} from 'react'
import type {Recommendation} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {recommendationLook} from '../lib/recommendationLook'

/** Collapsed list of recommendations that cannot be offered, with the reason. */
export function UnavailableRecommendations({recs}: { recs: Recommendation[] }) {
  const {t} = useI18n()
  const [open, setOpen] = useState(false)
  if (recs.length === 0) return null
  return (
    <section className="rounded-3xl bg-surface/50 ring-1 ring-white/5">
      <button onClick={() => setOpen(o => !o)} aria-expanded={open}
              className="no-drag w-full flex items-center gap-2 px-5 py-3.5 text-sm text-muted hover:text-text cursor-default">
        <Icon name="chevronRight" size={15} className={`transition-transform ${open ? 'rotate-90' : ''}`}/>
        {t('recommendations.unavailableTitle', {count: recs.length})}
      </button>
      {open && (
        <ul className="px-5 pb-4 flex flex-col gap-2">
          {recs.map(r => {
            const look = recommendationLook(r.id)
            const reason = t(`recommendations.reasons.${r.reason}`)
            return (
              <li key={r.id} className="flex items-center gap-3 opacity-80">
                <IconChip icon={look.icon} color="#9AA0A6" size="sm"/>
                <span className="text-sm flex-1 min-w-0 truncate">{t(`recommendations.items.${r.id}.title`)}</span>
                <span className="text-xs text-muted text-right max-w-[55%] truncate" title={r.detail || undefined}>
                  {reason.startsWith('recommendations.') ? r.detail : reason}
                </span>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}
