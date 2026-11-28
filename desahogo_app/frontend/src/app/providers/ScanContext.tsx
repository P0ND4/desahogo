import {createContext, useContext, type ReactNode} from 'react'
import {useScan} from '../../features/overview/hooks/useScan'

type ScanState = ReturnType<typeof useScan>

const ScanContext = createContext<ScanState | null>(null)

/** Owns the single scan for the whole app, so every section sees the same result. */
export function ScanProvider({children}: {children: ReactNode}) {
  const scan = useScan()
  return <ScanContext.Provider value={scan}>{children}</ScanContext.Provider>
}

export function useSharedScan(): ScanState {
  const scan = useContext(ScanContext)
  if (!scan) throw new Error('useSharedScan must be used inside <ScanProvider>')
  return scan
}
