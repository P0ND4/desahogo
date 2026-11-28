// Pure helpers for the Uninstaller section: sorting, searching and totals.
import type {AppDetail, AppLeftover, InstalledApp} from '../../../shared/lib/types'

export type AppSort = 'size' | 'name' | 'lastUsed'

export const APP_SORTS: readonly AppSort[] = ['size', 'name', 'lastUsed']

const fold = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

const byName = (a: InstalledApp, b: InstalledApp) =>
  a.name.localeCompare(b.name, undefined, {sensitivity: 'base'})

/** Sorted copy: size (largest first, unmeasured last), name, or last use (least recently used first). */
export function sortApps(apps: readonly InstalledApp[], sort: AppSort): InstalledApp[] {
  const out = [...apps]
  if (sort === 'size') out.sort((a, b) => b.bytes - a.bytes || byName(a, b))
  else if (sort === 'lastUsed') out.sort((a, b) => a.lastUsedMs - b.lastUsedMs || byName(a, b))
  else out.sort(byName)
  return out
}

/** Apps whose name or bundle ID contains the query, ignoring case and accents. */
export function filterApps(apps: readonly InstalledApp[], query: string): InstalledApp[] {
  const q = fold(query.trim())
  if (!q) return [...apps]
  return apps.filter(a => fold(a.name).includes(q) || fold(a.bundleId).includes(q))
}

/** Applies sizes measured by the backend, keyed by app path. */
export function withSizes(apps: readonly InstalledApp[], sizes: Record<string, number>): InstalledApp[] {
  return apps.map(a => (a.path in sizes ? {...a, bytes: sizes[a.path]} : a))
}

/** Space taken by the apps measured so far. */
export function measuredTotal(apps: readonly InstalledApp[]): number {
  return apps.reduce((s, a) => s + Math.max(0, a.bytes), 0)
}

export interface UninstallTotals {
  /** Bundle plus selected leftovers. */
  bytes: number
  leftovers: number
}

export function uninstallTotals(detail: AppDetail, selected: ReadonlySet<string>): UninstallTotals {
  const chosen = detail.leftovers.filter(l => selected.has(l.path))
  return {
    bytes: Math.max(0, detail.app.bytes) + chosen.reduce((s, l) => s + l.bytes, 0),
    leftovers: chosen.length,
  }
}

/** Selected leftover paths in display order; paths that are not leftovers of this app are dropped. */
export function selectedLeftovers(detail: AppDetail, selected: ReadonlySet<string>): string[] {
  return detail.leftovers.filter(l => selected.has(l.path)).map(l => l.path)
}

/** Found only by the app's name: vendors may share such folders, so the user must opt in. */
export function isPossibleLeftover(l: AppLeftover): boolean {
  return l.matchedBy === 'name'
}

/** Leftovers selected when an app is opened: every bundle ID match, no name-only match. */
export function defaultLeftoverSelection(detail: AppDetail): Set<string> {
  return new Set(detail.leftovers.filter(l => !isPossibleLeftover(l)).map(l => l.path))
}

export function toggleLeftover(selected: ReadonlySet<string>, path: string): Set<string> {
  const next = new Set(selected)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  return next
}

/** Initials of the first two words of an app name, for the icon chip. */
export function appMonogram(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  if (words.length === 0) return '?'
  return words.slice(0, 2).map(w => [...w][0].toUpperCase()).join('')
}

const CHIP_COLORS = ['#8AB4F8', '#C58AF9', '#F28B82', '#FDD663', '#81C995', '#78D9EC', '#FCAD70', '#FF8BCB']

/** Stable chip color for an app. */
export function appColor(bundleId: string): string {
  let h = 0
  for (const ch of bundleId) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  return CHIP_COLORS[h % CHIP_COLORS.length]
}
