import {useCallback, useEffect, useRef, useState} from 'react'
import {backend, demoSpaceMapPath, errorMessage} from '../../../shared/lib/backend'
import {forgetChild, parentPath} from '../lib/spacemap'
import type {SpaceFolder} from '../../../shared/lib/types'

/**
 * Navigation through the space map of the last scan. `scanKey` changes when a new
 * scan finishes, which reloads the current folder (or the root if it is gone).
 */
export function useSpaceMap(scanKey: unknown) {
  const [path, setPath] = useState(demoSpaceMapPath ?? '/')
  const [folder, setFolder] = useState<SpaceFolder | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [selected, setSelected] = useState<string | null>(null)
  // Ignores answers for a folder that is no longer the target.
  const target = useRef(path)

  const open = useCallback(async (next: string, fallbackToRoot = false) => {
    target.current = next
    setLoading(true)
    setError(null)
    try {
      const f = await backend.exploreFolder(next)
      if (target.current !== next) return
      setFolder(f)
      setPath(f.path)
      setSelected(null)
    } catch (e) {
      if (target.current !== next) return
      if (fallbackToRoot && next !== '/') {
        void open('/')
        return
      }
      setError(errorMessage(e))
    } finally {
      if (target.current === next) setLoading(false)
    }
  }, [])

  useEffect(() => {
    void open(target.current, true)
  }, [scanKey, open])

  const up = useCallback(() => {
    const p = parentPath(folder?.path ?? path)
    if (p !== null) void open(p)
  }, [folder, path, open])

  /** Drops a folder moved to the Trash from the current view. */
  const forget = useCallback((trashed: string) => {
    setFolder(prev => (prev ? forgetChild(prev, trashed) : prev))
    setSelected(prev => (prev === trashed ? null : prev))
  }, [])

  return {path, folder, loading, error, selected, setSelected, open, up, forget, reload: () => void open(path, true)}
}
