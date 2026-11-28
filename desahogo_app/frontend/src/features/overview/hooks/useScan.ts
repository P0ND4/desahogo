import {useCallback, useEffect, useState} from 'react'
import {backend, demoInitial, errorMessage} from '../../../shared/lib/backend'
import type {ScanProgress, ScanResult} from '../../../shared/lib/types'

export type ScanStatus = 'idle' | 'scanning' | 'done'

export function useScan() {
  const [status, setStatus] = useState<ScanStatus>(
    demoInitial.result ? 'done' : demoInitial.progress ? 'scanning' : 'idle',
  )
  const [progress, setProgress] = useState<ScanProgress | null>(demoInitial.progress)
  const [result, setResult] = useState<ScanResult | null>(demoInitial.result)
  const [error, setError] = useState<string | null>(null)
  const [startedAt, setStartedAt] = useState<number | null>(demoInitial.startedAt)

  useEffect(() => {
    const offs = [
      backend.onScanProgress(p => setProgress(p)),
      backend.onScanDone(r => {
        setResult(r)
        setStatus('done')
      }),
      backend.onScanError(msg => {
        setError(msg === 'context canceled' ? null : msg)
        setStatus(prev => (prev === 'scanning' ? 'idle' : prev))
      }),
    ]
    return () => offs.forEach(off => off())
  }, [])

  const start = useCallback(async () => {
    setError(null)
    setProgress(null)
    try {
      await backend.startScan()
      setStartedAt(Date.now())
      setStatus('scanning')
    } catch (e) {
      setError(errorMessage(e))
    }
  }, [])

  const cancel = useCallback(() => {
    void backend.cancelScan()
  }, [])

  /** Removes an item locally after it was trashed, keeping totals coherent. */
  const forgetItem = useCallback((path: string) => {
    setResult(prev => {
      if (!prev) return prev
      let removed = 0
      const categories = prev.report.categories.map(c => {
        const hit = c.topItems.find(i => i.path === path)
        if (!hit) return c
        removed = hit.bytes
        return {...c, bytes: c.bytes - hit.bytes, files: c.files - hit.files, topItems: c.topItems.filter(i => i !== hit)}
      })
      return {
        ...prev,
        report: {
          ...prev.report,
          totalBytes: prev.report.totalBytes - removed,
          categories,
          largestFiles: prev.report.largestFiles.filter(i => i.path !== path),
        },
      }
    })
  }, [])

  return {status, progress, result, error, startedAt, start, cancel, forgetItem}
}
