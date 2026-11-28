// Pure app navigation model: section ids, URL parsing and keyboard shortcuts. No React here.

/** Sidebar sections, in display order. Cmd+1…Cmd+6 follow this order. */
export const SECTIONS = ['overview', 'recommendations', 'spaceMap', 'duplicates', 'uninstaller', 'settings'] as const

export type SectionId = (typeof SECTIONS)[number]

export const DEFAULT_SECTION: SectionId = 'overview'

export function isSection(value: string | null | undefined): value is SectionId {
  return !!value && (SECTIONS as readonly string[]).includes(value)
}

/** Reads a section id (e.g. from `?section=`), falling back to the overview. */
export function parseSection(value: string | null | undefined): SectionId {
  return isSection(value) ? value : DEFAULT_SECTION
}

export interface ShortcutKey {
  key: string
  metaKey: boolean
  ctrlKey: boolean
  altKey: boolean
  shiftKey: boolean
}

/** Maps Cmd+<n> to the n-th section; anything else returns null. */
export function sectionForShortcut(e: ShortcutKey): SectionId | null {
  if (!e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return null
  if (!/^[1-9]$/.test(e.key)) return null
  return SECTIONS[Number(e.key) - 1] ?? null
}
