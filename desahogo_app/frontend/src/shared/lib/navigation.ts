// Pure app navigation model: section ids, URL parsing and keyboard shortcuts. No React here.

/** Sidebar sections, in display order. Cmd+1…Cmd+7 follow this order. */
export const SECTIONS = ['overview', 'recommendations', 'spaceMap', 'history', 'duplicates', 'uninstaller', 'settings'] as const

export type SectionId = (typeof SECTIONS)[number]

export const DEFAULT_SECTION: SectionId = 'overview'

export function isSection(value: string | null | undefined): value is SectionId {
  return !!value && (SECTIONS as readonly string[]).includes(value)
}

/** Short names accepted in `?section=` links. */
const ALIASES: Readonly<Record<string, SectionId>> = {map: 'spaceMap'}

/** Reads a section id (e.g. from `?section=`), falling back to the overview. */
export function parseSection(value: string | null | undefined): SectionId {
  if (value && Object.hasOwn(ALIASES, value)) return ALIASES[value]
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
