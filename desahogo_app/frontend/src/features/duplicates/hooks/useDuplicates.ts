import {useCallback, useEffect, useState} from 'react'
import {backend, demoDuplicatesInitial, errorMessage} from '../../../shared/lib/backend'
import type {DuplicateGroup, DuplicateProgress, DuplicatesReport, DuplicatesTrashResult} from '../../../shared/lib/types'
import {defaultSelection, keepNewest, keepOldest, selectedPaths, toggleCopy} from '../lib/duplicates'
import {togglePath} from '../../../shared/lib/recommendations'

export type DuplicatesStatus = 'idle' | 'scanning' | 'ready' | 'error'

const initialStatus = (): DuplicatesStatus =>
  demoDuplicatesInitial.progress ? 'scanning' : demoDuplicatesInitial.report ? 'ready' : 'idle'

const firstGroup = (r: DuplicatesReport | null) => new Set(r?.groups.slice(0, 1).map(g => g.id) ?? [])

/** Duplicate scan, copy selection and moving copies to the Trash. */
export function useDuplicates() {
  const [status, setStatus] = useState<DuplicatesStatus>(initialStatus)
  const [progress, setProgress] = useState<DuplicateProgress | null>(demoDuplicatesInitial.progress)
  const [report, setReport] = useState<DuplicatesReport | null>(demoDuplicatesInitial.report)
  const [selected, setSelected] = useState<ReadonlySet<string>>(
    () => (demoDuplicatesInitial.report ? defaultSelection(demoDuplicatesInitial.report) : new Set()))
  const [expanded, setExpanded] = useState<Set<string>>(() => firstGroup(demoDuplicatesInitial.report))
  const [startedAt, setStartedAt] = useState<number | null>(
    demoDuplicatesInitial.progress ? Date.now() - 23_000 : null)
  const [error, setError] = useState<string | null>(null)
  const [trashing, setTrashing] = useState(false)
  const [confirming, setConfirming] = useState(demoDuplicatesInitial.confirm)

  const showReport = useCallback((r: DuplicatesReport) => {
    setReport(r)
    setSelected(defaultSelection(r))
    setExpanded(firstGroup(r))
    setStatus('ready')
  }, [])

  useEffect(() => {
    const offs = [
      backend.onDuplicatesProgress(p => setProgress(p)),
      backend.onDuplicatesDone(showReport),
      backend.onDuplicatesError(msg => {
        setError(msg)
        setStatus('error')
      }),
      backend.onDuplicatesCancelled(() => setStatus(report ? 'ready' : 'idle')),
    ]
    return () => offs.forEach(off => off())
  }, [showReport, report])

  const start = useCallback(async () => {
    setError(null)
    setProgress(null)
    setConfirming(false)
    try {
      await backend.startDuplicateScan()
      setStartedAt(Date.now())
      setStatus('scanning')
    } catch (e) {
      setError(errorMessage(e))
      setStatus('error')
    }
  }, [])

  const cancel = useCallback(() => void backend.cancelDuplicateScan(), [])

  const toggle = useCallback((group: DuplicateGroup, path: string) => {
    setSelected(prev => toggleCopy(group, prev, path))
  }, [])

  const toggleExpanded = useCallback((id: string) => setExpanded(prev => togglePath(prev, id)), [])

  const selectOldest = useCallback(() => report && setSelected(keepOldest(report)), [report])
  const selectNewest = useCallback(() => report && setSelected(keepNewest(report)), [report])

  /** Moves the selected copies to the Trash. Throws the backend error. */
  const trash = useCallback(async (): Promise<DuplicatesTrashResult> => {
    if (!report) throw new Error('no duplicate scan')
    setTrashing(true)
    setConfirming(false)
    try {
      const res = await backend.trashDuplicates(selectedPaths(report, selected))
      setReport(res.report)
      // Keep the user's choices for the copies that are still there.
      const remaining = new Set(res.report.groups.flatMap(g => g.files.map(f => f.path)))
      setSelected(prev => new Set([...prev].filter(p => remaining.has(p))))
      return res
    } finally {
      setTrashing(false)
    }
  }, [report, selected])

  return {
    status, progress, report, selected, expanded, startedAt, error, trashing, confirming,
    start, cancel, toggle, toggleExpanded, selectOldest, selectNewest, trash,
    confirm: () => setConfirming(true), cancelConfirm: () => setConfirming(false),
  }
}
