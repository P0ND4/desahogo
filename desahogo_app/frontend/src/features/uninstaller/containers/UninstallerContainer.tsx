import {useCallback, useMemo} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {filterApps, measuredTotal, selectedLeftovers, sortApps, uninstallTotals} from '../lib/uninstaller'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useUninstaller} from '../hooks/useUninstaller'
import {AppListPanel} from '../components/AppListPanel'
import {AppDetailPanel} from '../components/AppDetailPanel'
import {UninstallConfirmDialog} from '../components/UninstallConfirmDialog'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

interface UninstallerContainerProps {
  home: string
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
  /** Called after something moved to the Trash (e.g. to refresh disk usage). */
  onChanged: () => void
}

/** Uninstaller section: app list, the selected app's leftovers and moving both to the Trash. */
export function UninstallerContainer({home, notify, describeError, onChanged}: UninstallerContainerProps) {
  const {t, locale} = useI18n()
  const u = useUninstaller()

  const visible = useMemo(() => sortApps(filterApps(u.apps, u.query), u.sort), [u.apps, u.query, u.sort])
  const selectedApp = u.apps.find(a => a.path === u.selectedPath) ?? u.detail?.app ?? null
  const totals = u.detail ? uninstallTotals(u.detail, u.chosen) : null
  const reveal = useCallback((path: string) => void backend.revealInFinder(path).catch(() => {}), [])

  const run = useCallback(async () => {
    const app = u.detail?.app.name ?? ''
    try {
      const res = await u.uninstall()
      if (res.movedItems > 0) onChanged()
      if (!res.appMoved) {
        notify('error', t('uninstaller.failedToast', {app, reason: res.failures[0]?.reason ?? t('errors.generic')}))
      } else if (res.failures.length > 0) {
        notify('error', t('uninstaller.partialToast', {app, failed: formatCount(res.failures.length, locale)}))
      } else {
        notify('success', t('uninstaller.movedToast', {app, size: formatBytes(res.movedBytes, locale)}))
      }
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [u, onChanged, notify, describeError, t, locale])

  if (u.status === 'error') {
    return (
      <div className="flex-1 flex flex-col items-center justify-center gap-4 px-8 pb-16 text-center">
        <span className="size-16 rounded-3xl bg-pink/12 text-pink grid place-items-center"><Icon name="alert" size={28}/></span>
        <h1 className="text-2xl font-semibold tracking-tight">{t('uninstaller.error')}</h1>
        <p className="text-sm text-muted max-w-sm">{describeError(u.error) ?? t('errors.generic')}</p>
        <Button variant="secondary" size="sm" icon="refresh" onClick={u.reload}>{t('uninstaller.reload')}</Button>
      </div>
    )
  }

  return (
    <div className="flex-1 min-h-0 flex flex-col pl-1 pr-6 pb-6 pt-1 gap-4">
      <p className="text-xs text-muted leading-relaxed max-w-2xl px-1">{t('uninstaller.subtitle')}</p>
      <div className="flex-1 min-h-0 grid gap-4 grid-cols-[minmax(0,1fr)_400px] xl:grid-cols-[minmax(0,1fr)_460px]">
        <AppListPanel apps={visible} total={u.apps.length} totalBytes={measuredTotal(u.apps)} loading={u.status === 'loading'}
                      measuring={u.measuring} query={u.query} sort={u.sort} selectedPath={u.selectedPath}
                      onQuery={u.setQuery} onSort={u.setSort} onSelect={path => void u.select(path)} onReload={u.reload}/>
        <AppDetailPanel app={selectedApp} detail={u.detail} loading={u.detailLoading}
                        error={u.detailError ? (describeError(u.detailError) ?? t('errors.generic')) : null}
                        home={home} chosen={u.chosen} totals={totals} removing={u.removing}
                        onToggle={u.toggle} onReveal={reveal} onUninstall={u.confirm}/>
      </div>
      {u.confirming && u.detail && totals && (
        <UninstallConfirmDialog detail={u.detail} leftovers={selectedLeftovers(u.detail, u.chosen)} totals={totals}
                                home={home} onCancel={u.cancelConfirm} onConfirm={() => void run()}/>
      )}
    </div>
  )
}
