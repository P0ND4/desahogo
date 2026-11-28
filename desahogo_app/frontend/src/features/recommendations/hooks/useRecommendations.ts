import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, demoRecommendationParams, errorMessage} from '../../../shared/lib/backend'
import type {Recommendation, RecommendationResult, RecommendationsReport} from '../../../shared/lib/types'
import {initialSelection, isSelectable, togglePath, toggleAll as toggleAllPaths} from '../../../shared/lib/recommendations'

export type RecommendationsStatus = 'loading' | 'ready' | 'error'

/** Analysis, item selection and actions of the Recommendations section. */
export function useRecommendations() {
  const [status, setStatus] = useState<RecommendationsStatus>('loading')
  const [report, setReport] = useState<RecommendationsReport | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [selected, setSelected] = useState<Record<string, Set<string>>>({})
  const [expanded, setExpanded] = useState<Set<string>>(
    () => new Set(demoRecommendationParams.expand ? [demoRecommendationParams.expand] : []))
  const [applying, setApplying] = useState<string | null>(null)
  const [confirming, setConfirming] = useState<string | null>(null)
  const demoConfirm = useRef(demoRecommendationParams.confirm)

  const analyze = useCallback(async () => {
    setStatus('loading')
    setError(null)
    try {
      const r = await backend.getRecommendations()
      setReport(r)
      // Items start selected (except opt-in ones); the user deselects what to keep.
      setSelected(Object.fromEntries(r.recommendations.map(x => [x.id, initialSelection(x)])))
      setStatus('ready')
      if (demoConfirm.current) {
        setConfirming(demoConfirm.current)
        demoConfirm.current = null
      }
    } catch (e) {
      setError(errorMessage(e))
      setStatus('error')
    }
  }, [])

  useEffect(() => {
    void analyze()
  }, [analyze])

  const toggleExpanded = useCallback((id: string) => setExpanded(prev => togglePath(prev, id)), [])

  const toggleItem = useCallback((id: string, path: string) => {
    setSelected(prev => ({...prev, [id]: togglePath(prev[id] ?? new Set(), path)}))
  }, [])

  const toggleAll = useCallback((r: Recommendation) => {
    setSelected(prev => ({...prev, [r.id]: toggleAllPaths(r, prev[r.id] ?? new Set())}))
  }, [])

  /** Runs a recommendation and re-analyzes. Throws the backend error. */
  const apply = useCallback(async (r: Recommendation): Promise<RecommendationResult> => {
    setApplying(r.id)
    setConfirming(null)
    try {
      const paths = isSelectable(r) ? r.items.map(i => i.path).filter(p => selected[r.id]?.has(p)) : []
      return await backend.applyRecommendation(r.id, paths)
    } finally {
      setApplying(null)
      void analyze()
    }
  }, [selected, analyze])

  return {
    status, report, error, selected, expanded, applying, confirming,
    analyze, toggleExpanded, toggleItem, toggleAll, apply,
    confirm: setConfirming, cancelConfirm: () => setConfirming(null),
  }
}
