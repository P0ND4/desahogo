import {useEffect} from 'react'
import {sectionForShortcut, type SectionId} from '../../shared/lib/navigation'

/** Cmd+1…Cmd+7 switch sections, in sidebar order. */
export function useSectionShortcuts(onSection: (id: SectionId) => void) {
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const id = sectionForShortcut(e)
      if (!id) return
      e.preventDefault()
      onSection(id)
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [onSection])
}
