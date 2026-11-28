import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, demoRecommendationParams, errorMessage} from '../../../shared/lib/backend'
import type {Recommendation, RecommendationResult, RecommendationsReport} from '../../../shared/lib/types'
import {afterApply, initialSelection, isSelectable, mergeSelection, togglePath, toggleAll as toggleAllPaths} from '../../../shared/lib/recommendations'

export type RecommendationsStatus = 'loading' | 'ready' | 'error'

/** Analysis, item selection and actions of the Recommendations section. */
export function useRecommendations() {
  const [status, setStatus] = useState<RecommendationsStatus>('loading')
  const [report, setReport] = useState<RecommendationsReport | null>(null)
  const [error, setError] = useState<string | null>(null)
  /** A background re-analysis is running while the current list stays visible. */
  const [refreshing, setRefreshing] = useState(false)
  const reportRef = useRef<RecommendationsReport | null>(null)
  const selectedRef = useRef<Record<string, Set<string>>>({})
  const [selected, setSelected] = useState<Record<string, Set<string>>>({})
  const [expanded, setExpanded] = useState<Set<string>>(
    () => new Set(demoRecommendationParams.expand ? [demoRecommendationParams.expand] : []))
  const [applying, setApplying] = useState<string | null>(null)
  const [confirming, setConfirming] = useState<string | null>(null)
  const demoConfirm = useRef(demoRecommendationParams.confirm)

  /** Analyzes again. Silent keeps the current list on screen and the user's choices. */
  const analyze = useCallback(async (silent = false) => {
    const keep = silent && reportRef.current !== null
    if (keep) setRefreshing(true)
    else setStatus('loading')
    setError(null)
    try {
      const r = await backend.getRecommendations()
      const nextSelected = keep
        ? mergeSelection(selectedRef.current, reportRef.current!.recommendations, r.recommendations)
        // Items start selected (except opt-in ones); the user deselects what to keep.
        : Object.fromEntries(r.recommendations.map(x => [x.id, initialSelection(x)]))
      reportRef.current = r
      selectedRef.current = nextSelected
      setReport(r)
      setSelected(nextSelected)
      setStatus('ready')
      if (demoConfirm.current) {
        setConfirming(demoConfirm.current)
        demoConfirm.current = null
      }
    } catch (e) {
      setError(errorMessage(e))
      if (!keep) setStatus('error')
    } finally {
      if (keep) setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    void analyze()
  }, [analyze])

  const toggleExpanded = useCallback((id: string) => setExpanded(prev => togglePath(prev, id)), [])

  const toggleItem = useCallback((id: string, path: string) => {
    setSelected(prev => {
      const next = {...prev, [id]: togglePath(prev[id] ?? new Set(), path)}
      selectedRef.current = next
      return next
    })
  }, [])

  const toggleAll = useCallback((r: Recommendation) => {
    setSelected(prev => {
      const next = {...prev, [r.id]: toggleAllPaths(r, prev[r.id] ?? new Set())}
      selectedRef.current = next
      return next
    })
  }, [])

  /**
   * Runs a recommendation, updates its card at once and refreshes the rest in
   * the background without hiding the list. Throws the backend error.
   */
  const apply = useCallback(async (r: Recommendation): Promise<RecommendationResult> => {
    setApplying(r.id)
    setConfirming(null)
    const paths = isSelectable(r) ? r.items.map(i => i.path).filter(p => selected[r.id]?.has(p)) : []
    try {
      const result = await backend.applyRecommendation(r.id, paths)
      if (reportRef.current) {
        const next = afterApply(reportRef.current, r, paths, result)
        reportRef.current = next
        setReport(next)
      }
      return result
    } finally {
      setApplying(null)
      void analyze(true)
    }
  }, [selected, analyze])

  return {
    status, report, error, selected, expanded, applying, confirming, refreshing,
    analyze, toggleExpanded, toggleItem, toggleAll, apply,
    confirm: setConfirming, cancelConfirm: () => setConfirming(null),
  }
}
