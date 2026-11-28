import {createContext, useContext, type ReactNode} from 'react'
import {useDuplicates} from '../../features/duplicates/hooks/useDuplicates'

type DuplicatesState = ReturnType<typeof useDuplicates>

const DuplicatesContext = createContext<DuplicatesState | null>(null)

/** Owns the duplicate scan for the whole app, so it keeps running while another section is open. */
export function DuplicatesProvider({children}: {children: ReactNode}) {
  const duplicates = useDuplicates()
  return <DuplicatesContext.Provider value={duplicates}>{children}</DuplicatesContext.Provider>
}

export function useSharedDuplicates(): DuplicatesState {
  const duplicates = useContext(DuplicatesContext)
  if (!duplicates) throw new Error('useSharedDuplicates must be used inside <DuplicatesProvider>')
  return duplicates
}
