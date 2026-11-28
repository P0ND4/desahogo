import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {withSetting} from '../../../shared/lib/settings'
import type {Settings} from '../../../shared/lib/types'

/** How long to wait for the slider to settle before saving. */
const SAVE_DELAY_MS = 250

/** Loads the settings and saves each change shortly after it is made. */
export function useSettings(onSaveError: (message: string) => void) {
  const [settings, setSettings] = useState<Settings | null>(null)
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')
  const [testing, setTesting] = useState(false)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const saved = useRef<Settings | null>(null)

  useEffect(() => {
    let alive = true
    backend.getSettings().then(s => {
      if (!alive) return
      saved.current = s
      setSettings(s)
      setStatus('ready')
    }, () => alive && setStatus('error'))
    return () => {
      alive = false
      if (timer.current) clearTimeout(timer.current)
    }
  }, [])

  const save = useCallback(async (next: Settings) => {
    try {
      const stored = await backend.saveSettings(next)
      saved.current = stored
      setSettings(current => (current && sameSettings(current, next) ? stored : current))
    } catch (e) {
      if (saved.current) setSettings(saved.current)
      onSaveError(errorMessage(e))
    }
  }, [onSaveError])

  const change = useCallback(<K extends keyof Settings>(key: K, value: Settings[K]) => {
    setSettings(current => {
      if (!current) return current
      const next = withSetting(current, key, value)
      if (timer.current) clearTimeout(timer.current)
      timer.current = setTimeout(() => void save(next), SAVE_DELAY_MS)
      return next
    })
  }, [save])

  /** Sends a sample alert; resolves to null on success or the error text. */
  const testAlert = useCallback(async (): Promise<string | null> => {
    setTesting(true)
    try {
      await backend.testAlert()
      return null
    } catch (e) {
      return errorMessage(e) || 'error'
    } finally {
      setTesting(false)
    }
  }, [])

  return {settings, status, testing, change, testAlert}
}

function sameSettings(a: Settings, b: Settings): boolean {
  const x = a.autoClean, y = b.autoClean
  return a.thresholdGB === b.thresholdGB && a.alertsEnabled === b.alertsEnabled &&
    a.showInMenuBar === b.showInMenuBar && a.keepInMenuBar === b.keepInMenuBar && a.openAtLogin === b.openAtLogin &&
    x.enabled === y.enabled && x.frequency === y.frequency && x.weekday === y.weekday && x.day === y.day &&
    x.hour === y.hour && x.minute === y.minute && x.sources.join() === y.sources.join()
}
