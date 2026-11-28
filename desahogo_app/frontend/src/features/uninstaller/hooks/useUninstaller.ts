import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, demoUninstallerParam, errorMessage} from '../../../shared/lib/backend'
import type {AppDetail, InstalledApp, UninstallResult} from '../../../shared/lib/types'
import {defaultLeftoverSelection, selectedLeftovers, sortApps, toggleLeftover, withSizes, type AppSort} from '../lib/uninstaller'

export type UninstallerStatus = 'loading' | 'ready' | 'error'

/** Installed apps, the selected app's leftovers and moving both to the Trash. */
export function useUninstaller() {
  const [status, setStatus] = useState<UninstallerStatus>('loading')
  const [apps, setApps] = useState<InstalledApp[]>([])
  const [measuring, setMeasuring] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [query, setQuery] = useState('')
  const [sort, setSort] = useState<AppSort>('size')
  const [selectedPath, setSelectedPath] = useState<string | null>(null)
  const [detail, setDetail] = useState<AppDetail | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailError, setDetailError] = useState<string | null>(null)
  const [chosen, setChosen] = useState<ReadonlySet<string>>(new Set())
  const [confirming, setConfirming] = useState(false)
  const [removing, setRemoving] = useState(false)
  // Ignores answers for an app that is no longer selected.
  const selection = useRef<string | null>(null)

  const select = useCallback(async (path: string | null) => {
    selection.current = path
    setSelectedPath(path)
    setConfirming(false)
    setDetail(null)
    setDetailError(null)
    if (!path) return
    setDetailLoading(true)
    try {
      const d = await backend.getAppLeftovers(path)
      if (selection.current !== path) return
      setDetail(d)
      setChosen(defaultLeftoverSelection(d))
      setApps(prev => prev.map(a => (a.path === path ? {...a, bytes: d.app.bytes, running: d.app.running} : a)))
    } catch (e) {
      if (selection.current === path) setDetailError(errorMessage(e))
    } finally {
      if (selection.current === path) setDetailLoading(false)
    }
  }, [])

  /** Lists the apps, then measures them. A silent reload keeps the current list on screen. */
  const load = useCallback(async (silent = false) => {
    if (!silent) setStatus('loading')
    setError(null)
    try {
      const list = await backend.listApps()
      setApps(list)
      setStatus('ready')
      setMeasuring(true)
      try {
        const sizes = await backend.measureApps()
        setApps(prev => withSizes(prev, sizes))
        return withSizes(list, sizes)
      } finally {
        setMeasuring(false)
      }
    } catch (e) {
      setError(errorMessage(e))
      setStatus('error')
      return []
    }
  }, [])

  useEffect(() => {
    void load().then(list => {
      if (demoUninstallerParam !== 'detail' && demoUninstallerParam !== 'confirm') return
      const first = sortApps(list, 'size').find(a => a.removable && !a.running) ?? list[0]
      if (!first) return
      void select(first.path).then(() => setConfirming(demoUninstallerParam === 'confirm'))
    })
  }, [load, select])

  const toggle = useCallback((path: string) => setChosen(prev => toggleLeftover(prev, path)), [])

  /** Moves the selected app and leftovers to the Trash, then refreshes the list. Throws the backend error. */
  const uninstall = useCallback(async (): Promise<UninstallResult> => {
    if (!detail) throw new Error('no app selected')
    setRemoving(true)
    setConfirming(false)
    try {
      const res = await backend.uninstallApp(detail.app.path, selectedLeftovers(detail, chosen))
      if (res.appMoved) {
        await select(null)
        void load(true)
      }
      return res
    } finally {
      setRemoving(false)
    }
  }, [detail, chosen, select, load])

  return {
    status, apps, measuring, error, query, sort, selectedPath, detail, detailLoading, detailError, chosen,
    confirming, removing,
    setQuery, setSort, select, toggle, uninstall, reload: () => void load(),
    confirm: () => setConfirming(true), cancelConfirm: () => setConfirming(false),
  }
}
