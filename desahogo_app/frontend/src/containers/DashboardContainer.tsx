import {useCallback, useEffect, useMemo, useState} from 'react'
import {backend, demoScene, errorMessage} from '../lib/backend'
import {formatBytes} from '../lib/format'
import {useOverview} from '../hooks/useOverview'
import {useScan} from '../hooks/useScan'
import {useQuickClean} from '../hooks/useQuickClean'
import {AppShell} from '../components/templates/AppShell'
import {TopBar} from '../components/organisms/TopBar'
import {IdleHero} from '../components/organisms/IdleHero'
import {ScanningView} from '../components/organisms/ScanningView'
import {ResultsSidebar} from '../components/organisms/ResultsSidebar'
import {CategoryDetail} from '../components/organisms/CategoryDetail'
import {QuickCleanDialog} from '../components/organisms/QuickCleanDialog'
import {Toast, type ToastMessage} from '../components/organisms/Toast'
import {PermissionBanner} from '../components/molecules/PermissionBanner'

const TAB_CATEGORY = 'category'
const TAB_LARGEST = 'largest'

export function DashboardContainer() {
  const {overview, refresh} = useOverview()
  const scan = useScan()
  const clean = useQuickClean(refresh)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [tab, setTab] = useState(TAB_CATEGORY)
  const [toast, setToast] = useState<ToastMessage | null>(null)

  const notify = useCallback((kind: ToastMessage['kind'], text: string) => {
    const id = Date.now()
    setToast({id, kind, text})
    setTimeout(() => setToast(t => (t?.id === id ? null : t)), 3200)
  }, [])

  useEffect(() => {
    if (demoScene === 'clean') void clean.show()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const categories = scan.result?.report.categories ?? []
  const selected = useMemo(
    () => categories.find(c => c.id === selectedId) ?? categories.find(c => c.bytes > 0) ?? null,
    [categories, selectedId],
  )

  const reveal = useCallback((path: string) => {
    backend.revealInFinder(path).catch(e => notify('error', errorMessage(e)))
  }, [notify])

  const trash = useCallback(async (path: string) => {
    const item = [...categories.flatMap(c => c.topItems), ...(scan.result?.report.largestFiles ?? [])]
      .find(i => i.path === path)
    try {
      await backend.moveToTrash(path)
      scan.forgetItem(path)
      void refresh()
      notify('success', `Moved ${item ? formatBytes(item.bytes) : 'item'} to the Trash`)
    } catch (e) {
      notify('error', errorMessage(e))
    }
  }, [categories, scan, refresh, notify])

  const home = overview?.home ?? ''
  const largest = scan.result?.report.largestFiles ?? []

  return (
    <AppShell
      header={
        <TopBar canRescan={scan.status === 'done'} scanning={scan.status === 'scanning'}
                onRescan={scan.start} onQuickClean={clean.show}/>
      }
      banner={overview && !overview.hasFullDiskAccess &&
        <PermissionBanner onOpenSettings={() => void backend.openFullDiskAccessSettings()}/>}
      overlay={
        <>
          {clean.open && (
            <QuickCleanDialog phase={clean.phase} preview={clean.preview} selected={clean.selected}
                              result={clean.result} home={home} error={clean.error} onToggle={clean.toggle}
                              onRun={clean.run} onEmptyTrash={clean.emptyTrash} onClose={clean.close}/>
          )}
          <Toast toast={toast}/>
        </>
      }
    >
      {scan.status === 'idle' && <IdleHero overview={overview} error={scan.error} onScan={scan.start}/>}
      {scan.status === 'scanning' && <ScanningView progress={scan.progress} home={home} onCancel={scan.cancel}/>}
      {scan.status === 'done' && scan.result && (
        <div className="flex-1 min-h-0 flex gap-4 px-6 pb-6 pt-3">
          <ResultsSidebar
            categories={categories}
            diskTotal={overview?.diskTotal ?? 0}
            diskFree={overview?.diskFree ?? 0}
            scannedBytes={scan.result.report.totalBytes}
            files={scan.result.report.totalFiles}
            durationMs={scan.result.durationMs}
            unreadable={scan.result.errors}
            selectedId={selected?.id ?? null}
            onSelect={id => {
              setSelectedId(id)
              setTab(TAB_CATEGORY)
            }}
          />
          {tab === TAB_LARGEST ? (
            <CategoryDetail
              title="Largest files" description="The biggest single files on your disk"
              color="#9B72CB" bytes={largest.reduce((s, i) => s + i.bytes, 0)} files={largest.length}
              items={largest} home={home}
              tabs={tabs} activeTab={tab} onTab={setTab} onReveal={reveal} onTrash={trash}
            />
          ) : selected && (
            <CategoryDetail
              title={selected.name} description={selected.description} color={selected.color}
              bytes={selected.bytes} files={selected.files} items={selected.topItems} home={home}
              tabs={tabs} activeTab={tab} onTab={setTab} onReveal={reveal} onTrash={trash}
            />
          )}
        </div>
      )}
    </AppShell>
  )
}

const tabs = [
  {id: TAB_CATEGORY, label: 'By category'},
  {id: TAB_LARGEST, label: 'Largest files'},
]
