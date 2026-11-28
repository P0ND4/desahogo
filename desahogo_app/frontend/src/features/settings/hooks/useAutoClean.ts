import {useCallback, useEffect, useState} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import type {AutoCleanRun, AutoCleanStatus} from '../../../shared/lib/types'

/**
 * Loads the automatic cleanup status and runs it on demand. `scheduleKey` changes when the
 * saved schedule changes, which reloads the next run time.
 */
export function useAutoClean(scheduleKey: string) {
  const [status, setStatus] = useState<AutoCleanStatus | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [running, setRunning] = useState(false)

  const load = useCallback(async () => {
    try {
      setStatus(await backend.getAutoCleanStatus())
      setError(null)
    } catch (e) {
      setError(errorMessage(e))
    }
  }, [])

  useEffect(() => {
    // Saves are debounced: reload a moment after the schedule settles.
    const timer = setTimeout(() => void load(), 400)
    return () => clearTimeout(timer)
  }, [scheduleKey, load])

  const runNow = useCallback(async (): Promise<AutoCleanRun> => {
    setRunning(true)
    try {
      return await backend.runAutoCleanNow()
    } finally {
      setRunning(false)
      void load()
    }
  }, [load])

  return {status, error, running: running || !!status?.running, runNow}
}
