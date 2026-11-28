import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, demoMoveParam, errorMessage} from '../../../shared/lib/backend'
import {moveTotals, volumeBlock, type MoveCandidate} from '../lib/move'
import type {ExternalVolume, MoveProgress, MoveResult} from '../../../shared/lib/types'

export type MoveStage = 'loading' | 'choose' | 'moving' | 'done' | 'cancelled' | 'error'

/** Lists drives, runs one verified move and follows its events. */
export function useMoveToDrive(items: MoveCandidate[], onFinished: (r: MoveResult) => void) {
  const [stage, setStage] = useState<MoveStage>('loading')
  const [volumes, setVolumes] = useState<ExternalVolume[]>([])
  const [selected, setSelected] = useState<string | null>(null)
  const [progress, setProgress] = useState<MoveProgress | null>(null)
  const [result, setResult] = useState<MoveResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const finished = useRef(onFinished)
  finished.current = onFinished

  const start = useCallback(async (mount: string) => {
    setError(null)
    setProgress(null)
    setStage('moving')
    try {
      await backend.startMoveToVolume(items.map(i => i.path), mount)
    } catch (e) {
      setError(errorMessage(e))
      setStage('error')
    }
  }, [items])

  const load = useCallback(async () => {
    setStage('loading')
    try {
      const list = await backend.listExternalVolumes()
      setVolumes(list)
      const totals = moveTotals(items)
      const first = list.find(v => volumeBlock(v, totals) === null)?.mount ?? null
      setSelected(first)
      setStage('choose')
      // Demo screenshots of the running and finished states.
      if (first && (demoMoveParam === 'moving' || demoMoveParam === 'done')) void start(first)
    } catch (e) {
      setError(errorMessage(e))
      setStage('error')
    }
  }, [items, start])

  useEffect(() => { void load() }, [load])

  useEffect(() => {
    const offs = [
      backend.onMoveProgress(p => setProgress(p)),
      backend.onMoveDone(r => {
        setResult(r)
        setStage('done')
        finished.current(r)
      }),
      backend.onMoveError(msg => {
        setError(msg)
        setStage('error')
      }),
      backend.onMoveCancelled(r => {
        setResult(r)
        setStage('cancelled')
        if (r.moved.length > 0) finished.current(r)
      }),
    ]
    return () => offs.forEach(off => off())
  }, [])

  const cancel = useCallback(() => { void backend.cancelMove() }, [])

  return {stage, volumes, selected, setSelected, progress, result, error, reload: load, start, cancel}
}
