import {useState} from 'react'
import type {Recommendation} from '../../../shared/lib/types'
import {formatBytes} from '../../../shared/lib/format'
import {isSelectable, selectedBytes, selectedCommands} from '../../../shared/lib/recommendations'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Checkbox} from '../../../shared/components/atoms/Checkbox'
import {Icon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {recommendationLook} from '../lib/recommendationLook'

interface RecommendationConfirmDialogProps {
  rec: Recommendation
  /** Selected items, for recommendations that act on a selection. */
  selected: ReadonlySet<string>
  onConfirm: () => void
  onCancel: () => void
}

/** Explicit confirmation for permanent actions: shows the exact commands and needs a checkbox. */
export function RecommendationConfirmDialog({rec, selected, onConfirm, onCancel}: RecommendationConfirmDialogProps) {
  const {t, locale} = useI18n()
  const [understood, setUnderstood] = useState(false)
  const look = recommendationLook(rec.id)
  const estimate = isSelectable(rec) ? selectedBytes(rec, selected) : rec.bytes > 0 ? rec.bytes : rec.purgeableBytes
  const commands = selectedCommands(rec, selected)

  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/55 backdrop-blur-md" role="dialog" aria-modal="true"
         aria-labelledby="confirm-title">
      <div className="w-[560px] max-w-[94vw] max-h-[90vh] flex flex-col rounded-[28px] bg-surface ring-1 ring-white/10 shadow-2xl overflow-hidden">
        <header className="relative px-7 pt-7 pb-4">
          <div className="pointer-events-none absolute -top-24 left-1/2 -translate-x-1/2 h-48 w-[420px] rounded-full
                          bg-[radial-gradient(closest-side,rgba(217,101,112,0.25),transparent)]"/>
          <div className="relative flex items-start gap-4">
            <div className="size-12 rounded-2xl bg-pink/15 text-pink grid place-items-center shrink-0">
              <Icon name="alert" size={24}/>
            </div>
            <div className="flex-1 min-w-0">
              <h2 id="confirm-title" className="text-xl font-semibold tracking-tight">{t('recommendations.confirm.title')}</h2>
              <p className="text-sm text-muted mt-1">{t('recommendations.confirm.body')}</p>
            </div>
            <button onClick={onCancel} className="no-drag text-muted hover:text-text cursor-default -mr-1"
                    title={t('recommendations.confirm.cancel')} aria-label={t('recommendations.confirm.cancel')}>
              <Icon name="close"/>
            </button>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-7 pb-5 flex flex-col gap-4">
          <div className="flex items-center gap-3 rounded-2xl bg-white/[0.04] px-4 py-3">
            <IconChip icon={look.icon} color={look.color} size="sm"/>
            <span className="flex-1 text-sm font-medium truncate">{t(`recommendations.items.${rec.id}.title`)}</span>
            <div className="text-right">
              <div className="text-[11px] text-muted">{t('recommendations.confirm.estimate')}</div>
              <div className="text-sm font-semibold tabular-nums">{t('recommendations.upTo', {size: formatBytes(estimate, locale)})}</div>
            </div>
          </div>
          <pre className="rounded-xl bg-black/40 ring-1 ring-white/5 px-3 py-2.5 text-xs font-mono text-text/90
                          whitespace-pre-wrap break-all select-text max-h-48 overflow-y-auto scrollbar-thin">
            {commands.map(c => `$ ${c}`).join('\n')}
          </pre>
          {rec.needsAdmin && (
            <p className="text-xs text-muted flex items-center gap-1.5"><Icon name="lock" size={13}/>{t('recommendations.needsAdmin')}</p>
          )}
          <div className="flex items-start gap-3 rounded-2xl ring-1 ring-pink/25 bg-pink/[0.06] px-4 py-3 cursor-default">
            <Checkbox checked={understood} label={t('recommendations.confirm.acknowledge')} onChange={() => setUnderstood(v => !v)}/>
            <span className="text-sm leading-snug" onClick={() => setUnderstood(v => !v)}>{t('recommendations.confirm.acknowledge')}</span>
          </div>
        </div>

        <footer className="flex items-center justify-end gap-3 px-7 py-4 border-t border-white/5 bg-white/[0.02]">
          <Button variant="ghost" onClick={onCancel}>{t('recommendations.confirm.cancel')}</Button>
          <Button variant="danger" icon="trash" disabled={!understood || commands.length === 0} onClick={onConfirm}>{t('recommendations.confirm.run')}</Button>
        </footer>
      </div>
    </div>
  )
}
