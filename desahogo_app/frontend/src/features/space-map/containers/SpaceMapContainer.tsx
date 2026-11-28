import {useCallback, useEffect, useMemo, useState} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {breadcrumbs, isTrashable, parentPath} from '../lib/spacemap'
import type {MoveResult, SpaceItem} from '../../../shared/lib/types'
import {canMoveToDrive, type MoveCandidate} from '../../move-to-drive/lib/move'
import {MoveToDriveContainer} from '../../move-to-drive/containers/MoveToDriveContainer'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {itemKey} from '../lib/spacemapKeys'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useSharedScan} from '../../../app/providers/ScanContext'
import {useSpaceMap} from '../hooks/useSpaceMap'
import {SpaceTreemap} from '../components/SpaceTreemap'
import {SpaceMapPanel} from '../components/SpaceMapPanel'
import {SpaceBreadcrumbs} from '../components/SpaceBreadcrumbs'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

interface SpaceMapContainerProps {
  home: string
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
  /** Called after something moved to the Trash (e.g. to refresh disk usage). */
  onChanged: () => void
}

/** Space map section: a treemap of the last scan you can explore folder by folder. */
export function SpaceMapContainer({home, notify, describeError, onChanged}: SpaceMapContainerProps) {
  const {t, locale} = useI18n()
  const scan = useSharedScan()
  const map = useSpaceMap(scan.result)
  const [hovered, setHovered] = useState<string | null>(null)
  const [moving, setMoving] = useState<MoveCandidate[] | null>(null)
  const {folder, up, open} = map

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Backspace' && e.key !== 'Escape') return
      if (e.metaKey || e.ctrlKey || e.altKey) return
      const el = e.target as HTMLElement | null
      if (el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.isContentEditable)) return
      e.preventDefault()
      up()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [up])

  const labelOf = useCallback((item: SpaceItem) => {
    if (item.kind === 'files') return t('spaceMap.ownFiles')
    if (item.kind === 'other') return t('spaceMap.otherItems', {count: formatCount(item.items, locale)})
    return item.name
  }, [t, locale])

  const reveal = useCallback((path: string) => {
    backend.revealInFinder(path).catch(e => notify('error', describeError(errorMessage(e)) ?? t('errors.generic')))
  }, [notify, describeError, t])

  const trash = useCallback(async (item: SpaceItem) => {
    try {
      await backend.moveToTrash(item.path)
      map.forget(item.path)
      scan.forgetItem(item.path)
      onChanged()
      notify('success', t('results.movedToast', {size: formatBytes(item.bytes, locale)}))
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [map, scan, onChanged, notify, describeError, t, locale])

  const canMove = useCallback((item: SpaceItem) => isTrashable(item) && canMoveToDrive(item.path, home), [home])
  const startMove = useCallback((item: SpaceItem) => {
    setMoving([{path: item.path, name: item.name, bytes: item.bytes, isFolder: true}])
  }, [])
  const moved = useCallback((r: MoveResult, volumeName: string) => {
    r.moved.forEach(m => {
      map.forget(m.source)
      scan.forgetItem(m.source)
    })
    onChanged()
    notify('success', t('move.toast', {size: formatBytes(r.movedBytes, locale), volume: volumeName}))
  }, [map, scan, onChanged, notify, t, locale])

  const select = useCallback((item: SpaceItem) => {
    const key = itemKey(item)
    map.setSelected(prev => (prev === key ? null : key))
  }, [map])

  const legend = useMemo(() => {
    const seen = new Map<string, string>()
    folder?.children.forEach(c => { if (c.kind !== 'other' && !seen.has(c.category)) seen.set(c.category, c.color) })
    return [...seen.entries()].slice(0, 8)
  }, [folder])

  if (!folder) {
    if (map.error) {
      return (
        <div className="flex-1 flex flex-col items-center justify-center gap-4 px-8 pb-16 text-center">
          <span className="size-16 rounded-3xl bg-pink/12 text-pink grid place-items-center"><Icon name="alert" size={28}/></span>
          <h1 className="text-2xl font-semibold tracking-tight">{t('spaceMap.error')}</h1>
          <p className="text-sm text-muted max-w-sm">{describeError(map.error) ?? t('errors.generic')}</p>
          <Button variant="secondary" size="sm" icon="refresh" onClick={map.reload}>{t('spaceMap.retry')}</Button>
        </div>
      )
    }
    return (
      <div className="flex-1 grid place-items-center text-sm text-muted">
        <span className="inline-flex items-center gap-2"><Icon name="refresh" size={15} className="animate-spin-slow"/>{t('spaceMap.loading')}</span>
      </div>
    )
  }

  const crumbs = breadcrumbs(folder.path, home)
  const folderLabel = folder.path === '/' ? t('spaceMap.root') : folder.name

  return (
    <div className="flex-1 min-h-0 flex flex-col pl-1 pr-6 pb-6 pt-1 gap-3">
      <div className="flex items-center justify-between gap-4 min-w-0">
        <SpaceBreadcrumbs crumbs={crumbs} canGoUp={parentPath(folder.path) !== null} isHome={!!home && folder.path === home}
                          onNavigate={p => void open(p)} onUp={up} onHome={() => void open(home || '/')}/>
        <span className="text-xs text-muted shrink-0 hidden 2xl:inline">{t('spaceMap.hint')}</span>
      </div>
      {map.error && (
        <p className="text-xs text-pink px-1">{describeError(map.error) ?? t('errors.generic')}</p>
      )}
      <div className="flex-1 min-h-0 grid gap-4 grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_380px]">
        <div className={`min-h-0 flex flex-col gap-2.5 transition-opacity ${map.loading ? 'opacity-70' : ''}`}>
          <SpaceTreemap folder={folder} home={home} highlighted={hovered} selected={map.selected}
                        onHover={setHovered} onOpen={item => void open(item.path)} onSelect={select}/>
          <ul className="flex flex-wrap items-center gap-x-4 gap-y-1 px-1 text-[11px] text-muted" aria-label={t('spaceMap.legend')}>
            {legend.map(([id, color]) => (
              <li key={id} className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full" style={{background: color}}/>{t(`categories.${id}.name`)}
              </li>
            ))}
          </ul>
        </div>
        <SpaceMapPanel folder={folder} folderLabel={folderLabel} home={home} labelOf={labelOf} highlighted={hovered}
                       selected={map.selected} onHover={setHovered} onOpen={item => void open(item.path)} onSelect={select}
                       onReveal={reveal} onTrash={item => void trash(item)}
                       onMove={startMove} canMove={canMove}/>
      </div>
      {moving && <MoveToDriveContainer items={moving} home={home} onMoved={moved} onClose={() => setMoving(null)}/>}
    </div>
  )
}
