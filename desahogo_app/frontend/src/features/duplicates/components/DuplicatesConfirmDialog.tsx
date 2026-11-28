import type {SelectionTotals} from '../lib/duplicates'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface DuplicatesConfirmDialogProps {
  paths: string[]
  totals: SelectionTotals
  home: string
  clones: boolean
  onConfirm: () => void
  onCancel: () => void
}

const LIST_LIMIT = 8

/** Confirmation before moving copies to the Trash: shows exactly which files move. */
export function DuplicatesConfirmDialog({paths, totals, home, clones, onConfirm, onCancel}: DuplicatesConfirmDialogProps) {
  const {t, locale} = useI18n()
  const shown = paths.slice(0, LIST_LIMIT)
  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/55 backdrop-blur-md" role="dialog" aria-modal="true"
         aria-labelledby="dup-confirm-title">
      <div className="w-[560px] max-w-[94vw] max-h-[90vh] flex flex-col rounded-[28px] bg-surface ring-1 ring-white/10 shadow-2xl overflow-hidden">
        <header className="relative px-7 pt-7 pb-4">
          <div className="pointer-events-none absolute -top-24 left-1/2 -translate-x-1/2 h-48 w-[420px] rounded-full
                          bg-[radial-gradient(closest-side,rgba(66,133,244,0.22),transparent)]"/>
          <div className="relative flex items-start gap-4">
            <div className="size-12 rounded-2xl bg-blue/15 text-blue grid place-items-center shrink-0">
              <Icon name="trash" size={24}/>
            </div>
            <div className="flex-1 min-w-0">
              <h2 id="dup-confirm-title" className="text-xl font-semibold tracking-tight">{t('duplicates.confirm.title')}</h2>
              <p className="text-sm text-muted mt-1">{t('duplicates.confirm.body')}</p>
            </div>
            <button onClick={onCancel} className="no-drag text-muted hover:text-text cursor-default -mr-1"
                    title={t('duplicates.confirm.cancel')} aria-label={t('duplicates.confirm.cancel')}>
              <Icon name="close"/>
            </button>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-7 pb-5 flex flex-col gap-3">
          <div className="flex items-center justify-between rounded-2xl bg-white/[0.04] px-4 py-3">
            <span className="text-sm">
              {t('duplicates.confirm.summary', {count: formatCount(totals.files, locale), groups: formatCount(totals.groups, locale)})}
            </span>
            <span className="text-sm font-semibold tabular-nums">{formatBytes(totals.bytes, locale)}</span>
          </div>
          <ul className="rounded-xl bg-black/30 ring-1 ring-white/5 px-3 py-2 text-xs font-mono text-text/85 space-y-1">
            {shown.map(p => <li key={p} className="truncate" title={p}>{shortenPath(p, home)}</li>)}
            {paths.length > shown.length && (
              <li className="text-muted font-sans">{t('duplicates.confirm.more', {count: formatCount(paths.length - shown.length, locale)})}</li>
            )}
          </ul>
          {clones && (
            <p className="text-[11px] text-muted flex items-start gap-1.5">
              <Icon name="layers" size={13} className="text-blue shrink-0 mt-px"/>{t('duplicates.cloneNote')}
            </p>
          )}
        </div>

        <footer className="flex items-center justify-end gap-3 px-7 py-4 border-t border-white/5 bg-white/[0.02]">
          <Button variant="ghost" onClick={onCancel}>{t('duplicates.confirm.cancel')}</Button>
          <Button variant="primary" icon="trash" onClick={onConfirm}>{t('duplicates.confirm.run')}</Button>
        </footer>
      </div>
    </div>
  )
}
