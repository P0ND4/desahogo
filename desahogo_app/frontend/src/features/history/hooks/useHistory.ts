import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {baselineFor, type CompareMode} from '../lib/history'
import type {GrowthReport, HistoryOverview} from '../../../shared/lib/types'

/**
 * Loads the recorded scans and free space series, and compares the latest scan with the
 * one the compare mode picks. `scanKey` changes when a new scan finishes, which reloads.
 */
export function useHistory(scanKey: unknown) {
  const [overview, setOverview] = useState<HistoryOverview | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [mode, setMode] = useState<CompareMode>('week')
  const [report, setReport] = useState<GrowthReport | null>(null)
  const [comparing, setComparing] = useState(false)
  const [compareError, setCompareError] = useState<string | null>(null)
  // Ignores comparisons that are no longer the latest request.
  const request = useRef(0)

  const load = useCallback(async () => {
    setError(null)
    try {
      setOverview(await backend.getHistory())
    } catch (e) {
      setError(errorMessage(e))
    }
  }, [])

  useEffect(() => {
    void load()
  }, [scanKey, load])

  useEffect(() => {
    const fromId = overview ? baselineFor(overview.snapshots, mode) : null
    const id = ++request.current
    if (!fromId) {
      setReport(null)
      return
    }
    setComparing(true)
    setCompareError(null)
    backend.compareSnapshots(fromId, '')
      .then(r => { if (request.current === id) setReport(r) })
      .catch(e => { if (request.current === id) setCompareError(errorMessage(e)) })
      .finally(() => { if (request.current === id) setComparing(false) })
  }, [overview, mode])

  return {overview, error, reload: () => void load(), mode, setMode, report, comparing, compareError}
}
