import type {AppDetail} from '../../../shared/lib/types'
import type {UninstallTotals} from '../lib/uninstaller'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'

interface UninstallConfirmDialogProps {
  detail: AppDetail
  leftovers: string[]
  totals: UninstallTotals
  home: string
  onConfirm: () => void
  onCancel: () => void
}

const LIST_LIMIT = 8

/** Confirmation before moving an app and its leftovers to the Trash: lists exactly what moves. */
export function UninstallConfirmDialog({detail, leftovers, totals, home, onConfirm, onCancel}: UninstallConfirmDialogProps) {
  const {t, locale} = useI18n()
  const app = detail.app.name
  const leftoverBytes = totals.bytes - Math.max(0, detail.app.bytes)
  const paths = [detail.app.path, ...leftovers]
  const shown = paths.slice(0, LIST_LIMIT)
  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/55 backdrop-blur-md" role="dialog" aria-modal="true"
         aria-labelledby="uninstall-confirm-title">
      <div className="w-[560px] max-w-[94vw] max-h-[90vh] flex flex-col rounded-[28px] bg-surface ring-1 ring-white/10 shadow-2xl overflow-hidden">
        <header className="relative px-7 pt-7 pb-4">
          <div className="pointer-events-none absolute -top-24 left-1/2 -translate-x-1/2 h-48 w-[420px] rounded-full
                          bg-[radial-gradient(closest-side,rgba(66,133,244,0.22),transparent)]"/>
          <div className="relative flex items-start gap-4">
            <div className="size-12 rounded-2xl bg-blue/15 text-blue grid place-items-center shrink-0">
              <Icon name="trash" size={24}/>
            </div>
            <div className="flex-1 min-w-0">
              <h2 id="uninstall-confirm-title" className="text-xl font-semibold tracking-tight">
                {leftovers.length > 0 ? t('uninstaller.confirm.title', {app}) : t('uninstaller.confirm.titleAppOnly', {app})}
              </h2>
              <p className="text-sm text-muted mt-1">{t('uninstaller.confirm.body')}</p>
            </div>
            <button onClick={onCancel} className="no-drag text-muted hover:text-text cursor-default -mr-1"
                    title={t('uninstaller.confirm.cancel')} aria-label={t('uninstaller.confirm.cancel')}>
              <Icon name="close"/>
            </button>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-7 pb-5 flex flex-col gap-3">
          <div className="rounded-2xl bg-white/[0.04] divide-y divide-white/5">
            <Row label={t('uninstaller.confirm.appRow', {app})} value={formatBytes(Math.max(0, detail.app.bytes), locale)}/>
            <Row label={t('uninstaller.confirm.leftoversRow', {count: formatCount(leftovers.length, locale)})}
                 value={formatBytes(leftoverBytes, locale)}/>
            <Row label={t('uninstaller.confirm.totalRow')} value={formatBytes(totals.bytes, locale)} strong/>
          </div>
          <ul className="rounded-xl bg-black/30 ring-1 ring-white/5 px-3 py-2 text-xs font-mono text-text/85 space-y-1">
            {shown.map(p => <li key={p} className="truncate" title={p}>{shortenPath(p, home)}</li>)}
            {paths.length > shown.length && (
              <li className="text-muted font-sans">{t('uninstaller.confirm.more', {count: formatCount(paths.length - shown.length, locale)})}</li>
            )}
          </ul>
        </div>

        <footer className="flex items-center justify-end gap-3 px-7 py-4 border-t border-white/5 bg-white/[0.02]">
          <Button variant="ghost" onClick={onCancel}>{t('uninstaller.confirm.cancel')}</Button>
          <Button variant="primary" icon="trash" onClick={onConfirm}>{t('uninstaller.confirm.run')}</Button>
        </footer>
      </div>
    </div>
  )
}

function Row({label, value, strong}: {label: string, value: string, strong?: boolean}) {
  return (
    <div className="flex items-center justify-between gap-4 px-4 py-2.5">
      <span className={`text-sm truncate ${strong ? 'font-medium' : ''}`}>{label}</span>
      <span className={`text-sm tabular-nums shrink-0 ${strong ? 'font-semibold' : 'text-muted'}`}>{value}</span>
    </div>
  )
}
