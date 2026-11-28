// Pure helpers for the Recommendations section. No React here.
import type {Recommendation, RecommendationItem} from './types'

export const TIME_MACHINE_ID = 'time_machine_snapshots'

export interface RecommendationGroups {
  /** Available, actionable recommendations, largest first. */
  actionable: Recommendation[]
  /** Time Machine snapshots and purgeable space, shown on their own card. */
  timeMachine: Recommendation | null
  unavailable: Recommendation[]
}

export function groupRecommendations(recs: Recommendation[]): RecommendationGroups {
  const out: RecommendationGroups = {actionable: [], timeMachine: null, unavailable: []}
  for (const r of recs) {
    if (!r.available) out.unavailable.push(r)
    else if (r.id === TIME_MACHINE_ID) out.timeMachine = r
    else if (r.actionable) out.actionable.push(r)
    else out.unavailable.push(r)
  }
  out.actionable.sort((a, b) => b.bytes - a.bytes)
  return out
}

export const isTrash = (r: Recommendation) => r.kind === 'trash'

/** Whether the action applies only to the items the user selects. */
export const isSelectable = (r: Recommendation) => r.selectable ?? isTrash(r)

/** Items start selected unless the backend marks them as opt-in. */
export function initialSelection(r: Recommendation): Set<string> {
  return new Set(r.items.filter(i => !i.deselected).map(i => i.path))
}

/** Exact commands the action runs: one per selected item for per-item commands, else the fixed ones. */
export function selectedCommands(r: Recommendation, selected: ReadonlySet<string>): string[] {
  if (!isSelectable(r) || !r.items.some(i => i.command)) return r.commands
  return r.items.filter(i => i.command && selected.has(i.path)).map(i => i.command!)
}

export interface ItemGroup {
  /** Group key ('' for ungrouped items). */
  group: string
  bytes: number
  items: RecommendationItem[]
}

/** Groups items by their group key, keeping the order in which groups and items first appear. */
export function groupItems(items: RecommendationItem[]): ItemGroup[] {
  const groups = new Map<string, ItemGroup>()
  for (const it of items) {
    const key = it.group ?? ''
    let g = groups.get(key)
    if (!g) {
      g = {group: key, bytes: 0, items: []}
      groups.set(key, g)
    }
    g.items.push(it)
    g.bytes += it.bytes
  }
  return [...groups.values()]
}

/** Bytes the action would free: the selected items for selectable recommendations, else the estimate. */
export function selectedBytes(r: Recommendation, selected: ReadonlySet<string>): number {
  if (!isSelectable(r)) return r.bytes
  return r.items.reduce((s, it) => s + (selected.has(it.path) ? it.bytes : 0), 0)
}

export function togglePath(selected: ReadonlySet<string>, path: string): Set<string> {
  const next = new Set(selected)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  return next
}

/** Selects every item, or none when all are already selected. */
export function toggleAll(r: Recommendation, selected: ReadonlySet<string>): Set<string> {
  const all = r.items.every(it => selected.has(it.path))
  return all ? new Set() : new Set(r.items.map(it => it.path))
}

export function canApply(r: Recommendation, selected: ReadonlySet<string>): boolean {
  if (!r.available || !r.actionable) return false
  return !isSelectable(r) || r.items.some(it => selected.has(it.path))
}

/** Parses a tmutil snapshot date (YYYY-MM-DD-HHMMSS, local time). */
export function parseSnapshotDate(value: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})-(\d{2})(\d{2})(\d{2})$/.exec(value)
  if (!m) return null
  const [, y, mo, d, h, mi, s] = m.map(Number)
  return new Date(y, mo - 1, d, h, mi, s)
}
