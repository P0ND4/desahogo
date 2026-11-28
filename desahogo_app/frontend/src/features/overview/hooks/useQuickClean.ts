import {useCallback, useState} from 'react'
import {backend, demoInitial, errorMessage} from '../../../shared/lib/backend'
import type {CleanPreview, CleanResult} from '../../../shared/lib/types'
import type {CleanPhase} from '../components/QuickCleanDialog'

export function useQuickClean(onCleaned: () => void) {
  const [open, setOpen] = useState(demoInitial.cleanResult !== null)
  const [phase, setPhase] = useState<CleanPhase>(demoInitial.cleanResult ? 'done' : 'loading')
  const [preview, setPreview] = useState<CleanPreview | null>(null)
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [result, setResult] = useState<CleanResult | null>(demoInitial.cleanResult)
  const [error, setError] = useState<string | null>(null)

  const show = useCallback(async () => {
    setOpen(true)
    setPhase('loading')
    setResult(null)
    setError(null)
    try {
      const p = await backend.previewQuickClean()
      setPreview(p)
      setSelected(new Set(p.targets.filter(t => t.items > 0).map(t => t.id)))
      setPhase('preview')
    } catch (e) {
      setError(errorMessage(e))
      setPhase('preview')
    }
  }, [])

  const toggle = useCallback((id: string) => {
    setSelected(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }, [])

  const run = useCallback(async () => {
    setPhase('running')
    setError(null)
    try {
      setResult(await backend.runQuickClean([...selected]))
      setPhase('done')
      onCleaned()
    } catch (e) {
      setError(errorMessage(e))
      setPhase('preview')
    }
  }, [selected, onCleaned])

  const emptyTrash = useCallback(async () => {
    try {
      await backend.emptyTrash()
      onCleaned()
      setOpen(false)
    } catch (e) {
      setError(errorMessage(e))
    }
  }, [onCleaned])

  const close = useCallback(() => setOpen(false), [])

  return {open, phase, preview, selected, result, error, show, toggle, run, emptyTrash, close}
}
