import {useCallback, useEffect, useMemo, useRef, useState} from 'react'
import {backend, demoMoveParam, errorMessage} from '../../../shared/lib/backend'
import {canMoveToDrive, type MoveCandidate} from '../../move-to-drive/lib/move'
import {formatBytes} from '../../../shared/lib/format'
import type {Item, MoveResult, Overview, ScanResult} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useSharedScan} from '../../../app/providers/ScanContext'
import {IdleHero} from '../components/IdleHero'
import {ScanningView} from '../components/ScanningView'
import {StorageOverview} from '../components/StorageOverview'
import {ReclaimCard} from '../components/ReclaimCard'
import {CategoryList} from '../components/CategoryList'
import {CategoryDetail} from '../components/CategoryDetail'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'
import {categoryIcon} from '../../../shared/components/atoms/Icon'
import {MoveToDriveContainer} from '../../move-to-drive/containers/MoveToDriveContainer'

const TAB_CATEGORY = 'category'
const TAB_LARGEST = 'largest'

const toCandidate = (i: Item): MoveCandidate => ({path: i.path, name: i.name, bytes: i.bytes, isFolder: i.isGroup})

/** Demo deep link (`&move=…`): the largest movable file of the scan. */
function demoMoveItems(result: ScanResult | null, home: string): MoveCandidate[] | null {
  if (!demoMoveParam || !result) return null
  const first = result.report.largestFiles.find(i => canMoveToDrive(i.path, home) && !i.path.includes('/Library/'))
  return first ? [toCandidate(first)] : null
}

interface OverviewContainerProps {
  overview: Overview | null
  refreshOverview: () => Promise<void> | void
  onQuickClean: () => void
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
}

/** Overview section: idle hero → scanning → results. */
export function OverviewContainer({overview, refreshOverview, onQuickClean, notify, describeError}: OverviewContainerProps) {
  const {t, locale, categoryName, categoryDescription} = useI18n()
  const scan = useSharedScan()
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [tab, setTab] = useState(TAB_CATEGORY)
  const [moving, setMoving] = useState<MoveCandidate[] | null>(null)
  const demoOpened = useRef(false)
  useEffect(() => {
    if (demoOpened.current) return
    const items = demoMoveItems(scan.result, overview?.home ?? '')
    if (items) {
      demoOpened.current = true
      setMoving(items)
    }
  }, [scan.result, overview?.home])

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
      void refreshOverview()
      notify('success', t('results.movedToast', {size: formatBytes(item?.bytes ?? 0, locale)}))
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [categories, scan, refreshOverview, notify, describeError, t, locale])

  const moved = useCallback((r: MoveResult, volumeName: string) => {
    r.moved.forEach(m => scan.forgetItem(m.source))
    void refreshOverview()
    notify('success', t('move.toast', {size: formatBytes(r.movedBytes, locale), volume: volumeName}))
  }, [scan, refreshOverview, notify, t, locale])

  const home = overview?.home ?? ''
  const canMove = useCallback((i: Item) => canMoveToDrive(i.path, home), [home])
  const startMove = useCallback((i: Item) => setMoving([toCandidate(i)]), [])
  const largest = scan.result?.report.largestFiles ?? []
  const tabs = [
    {id: TAB_CATEGORY, label: t('results.tabCategory')},
    {id: TAB_LARGEST, label: t('results.tabLargest')},
  ]

  return (
    <>
      {scan.status === 'idle' && <IdleHero overview={overview} error={describeError(scan.error)} onScan={scan.start}/>}
      {scan.status === 'scanning' && (
        <ScanningView progress={scan.progress} startedAt={scan.startedAt} home={home} onCancel={scan.cancel}
                      diskUsed={overview ? overview.diskTotal - overview.diskFree : 0}
                      categories={overview?.categories ?? []}/>
      )}
      {scan.status === 'done' && scan.result && (
        <div className="flex-1 min-h-0 grid grid-rows-[auto_minmax(0,1fr)] gap-4 pl-1 pr-6 pb-6 pt-1">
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
            <ReclaimCard bytes={reclaimableBytes} onQuickClean={onQuickClean}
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
                onReveal={reveal} onTrash={trash} onMove={startMove} canMove={canMove}
              />
            ) : selected && (
              <CategoryDetail
                title={categoryName(selected)} description={categoryDescription(selected)}
                icon={categoryIcon(selected.id)} color={selected.color}
                bytes={selected.bytes} files={selected.files} items={selected.topItems} home={home}
                tabs={tabs} activeTab={tab} onTab={setTab} onReveal={reveal} onTrash={trash}
                onMove={startMove} canMove={canMove}
              />
            )}
          </div>
        </div>
      )}
      {moving && (
        <MoveToDriveContainer items={moving} home={home} onMoved={moved} onClose={() => setMoving(null)}/>
      )}
    </>
  )
}
