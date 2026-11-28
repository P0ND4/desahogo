import {useCallback, useEffect, useMemo, useState} from 'react'
import {backend, demoScene, errorMessage} from '../lib/backend'
import {formatBytes} from '../lib/format'
import {useI18n} from '../i18n/I18nProvider'
import {useOverview} from '../hooks/useOverview'
import {useScan} from '../hooks/useScan'
import {useQuickClean} from '../hooks/useQuickClean'
import {AppShell} from '../components/templates/AppShell'
import {TopBar} from '../components/organisms/TopBar'
import {IdleHero} from '../components/organisms/IdleHero'
import {ScanningView} from '../components/organisms/ScanningView'
import {StorageOverview} from '../components/organisms/StorageOverview'
import {ReclaimCard} from '../components/organisms/ReclaimCard'
import {CategoryList} from '../components/organisms/CategoryList'
import {CategoryDetail} from '../components/organisms/CategoryDetail'
import {QuickCleanDialog} from '../components/organisms/QuickCleanDialog'
import {Toast, type ToastMessage} from '../components/organisms/Toast'
import {PermissionBanner} from '../components/molecules/PermissionBanner'
import {categoryIcon} from '../components/atoms/Icon'

const TAB_CATEGORY = 'category'
const TAB_LARGEST = 'largest'

export function DashboardContainer() {
  const {t, locale, categoryName, categoryDescription} = useI18n()
  const {overview, refresh} = useOverview()
  const scan = useScan()
  const clean = useQuickClean(refresh)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [tab, setTab] = useState(TAB_CATEGORY)
  const [toast, setToast] = useState<ToastMessage | null>(null)

  useEffect(() => {
    if (demoScene === 'clean') void clean.show()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  /** Maps backend errors to translated messages. */
  const describeError = useCallback((raw: string | null) => {
    if (!raw) return null
    if (/protected/i.test(raw)) return t('errors.protected')
    if (/already running/i.test(raw)) return t('errors.scanRunning')
    return raw
  }, [t])

  const notify = useCallback((kind: ToastMessage['kind'], text: string) => {
    const id = Date.now()
    setToast({id, kind, text})
    setTimeout(() => setToast(current => (current?.id === id ? null : current)), 3200)
  }, [])

  const categories = scan.result?.report.categories ?? []
  const selected = useMemo(
    () => categories.find(c => c.id === selectedId) ?? categories.find(c => c.bytes > 0) ?? null,
    [categories, selectedId],
  )
  const reclaimable = categories.filter(c => c.reclaimable && c.bytes > 0)
  const reclaimableBytes = reclaimable.reduce((s, c) => s + c.bytes, 0)

  const select = useCallback((id: string) => {
    setSelectedId(id)
    setTab(TAB_CATEGORY)
  }, [])

  const reveal = useCallback((path: string) => {
    backend.revealInFinder(path).catch(e => notify('error', describeError(errorMessage(e)) ?? t('errors.generic')))
  }, [notify, describeError, t])

  const trash = useCallback(async (path: string) => {
    const item = [...categories.flatMap(c => c.topItems), ...(scan.result?.report.largestFiles ?? [])]
      .find(i => i.path === path)
    try {
      await backend.moveToTrash(path)
      scan.forgetItem(path)
      void refresh()
      notify('success', t('results.movedToast', {size: formatBytes(item?.bytes ?? 0, locale)}))
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [categories, scan, refresh, notify, describeError, t, locale])

  const home = overview?.home ?? ''
  const largest = scan.result?.report.largestFiles ?? []
  const tabs = [
    {id: TAB_CATEGORY, label: t('results.tabCategory')},
    {id: TAB_LARGEST, label: t('results.tabLargest')},
  ]

  return (
    <AppShell
      header={
        <TopBar canRescan={scan.status === 'done'} scanning={scan.status === 'scanning'}
                onRescan={scan.start} onQuickClean={clean.show} onZoom={backend.toggleMaximise}/>
      }
      banner={overview && !overview.hasFullDiskAccess &&
        <PermissionBanner onOpenSettings={() => void backend.openFullDiskAccessSettings()}/>}
      overlay={
        <>
          {clean.open && (
            <QuickCleanDialog phase={clean.phase} preview={clean.preview} selected={clean.selected}
                              result={clean.result} home={home} error={describeError(clean.error)}
                              onToggle={clean.toggle} onRun={clean.run} onEmptyTrash={clean.emptyTrash}
                              onClose={clean.close}/>
          )}
          <Toast toast={toast}/>
        </>
      }
    >
      {scan.status === 'idle' && <IdleHero overview={overview} error={describeError(scan.error)} onScan={scan.start}/>}
      {scan.status === 'scanning' && (
        <ScanningView progress={scan.progress} startedAt={scan.startedAt} home={home} onCancel={scan.cancel}
                      diskUsed={overview ? overview.diskTotal - overview.diskFree : 0}
                      categories={overview?.categories ?? []}/>
      )}
      {scan.status === 'done' && scan.result && (
        <div className="flex-1 min-h-0 grid grid-rows-[auto_minmax(0,1fr)] gap-4 px-6 pb-6 pt-1">
          <div className="grid gap-4 grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_380px]">
            <StorageOverview
              categories={categories}
              diskTotal={overview?.diskTotal ?? 0}
              diskFree={overview?.diskFree ?? 0}
              files={scan.result.report.totalFiles}
              durationMs={scan.result.durationMs}
              unreadable={scan.result.errors}
              onSelect={select}
            />
            <ReclaimCard bytes={reclaimableBytes} onQuickClean={clean.show}
                         onReview={() => reclaimable[0] && select(reclaimable[0].id)}/>
          </div>
          <div className="min-h-0 grid gap-4 grid-cols-[320px_minmax(0,1fr)] xl:grid-cols-[380px_minmax(0,1fr)]">
            <CategoryList categories={categories} scannedBytes={scan.result.report.totalBytes}
                          selectedId={tab === TAB_CATEGORY ? selected?.id ?? null : null} onSelect={select}/>
            {tab === TAB_LARGEST ? (
              <CategoryDetail
                title={t('results.largestTitle')} description={t('results.largestDescription')}
                icon="file" color="#9B72CB" bytes={largest.reduce((s, i) => s + i.bytes, 0)} files={largest.length}
                items={largest} home={home} tabs={tabs} activeTab={tab} onTab={setTab}
                onReveal={reveal} onTrash={trash}
              />
            ) : selected && (
              <CategoryDetail
                title={categoryName(selected)} description={categoryDescription(selected)}
                icon={categoryIcon(selected.id)} color={selected.color}
                bytes={selected.bytes} files={selected.files} items={selected.topItems} home={home}
                tabs={tabs} activeTab={tab} onTab={setTab} onReveal={reveal} onTrash={trash}
              />
            )}
          </div>
        </div>
      )}
    </AppShell>
  )
}
