import {useCallback, useEffect, useState} from 'react'
import {backend} from '../../../shared/lib/backend'
import type {Overview} from '../../../shared/lib/types'

export function useOverview() {
  const [overview, setOverview] = useState<Overview | null>(null)

  const refresh = useCallback(async () => {
    try {
      setOverview(await backend.getOverview())
    } catch {
      // keep the previous value; the dashboard still works without disk stats
    }
  }, [])

  useEffect(() => {
    void refresh()
    const onFocus = () => void refresh()
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [refresh])

  return {overview, refresh}
}
