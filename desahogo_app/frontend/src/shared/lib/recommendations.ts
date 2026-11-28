// Pure helpers for the Recommendations section. No React here.
import type {Recommendation, RecommendationItem, RecommendationsReport, RecommendationResult} from './types'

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

/**
 * Updates the report right after a recommendation ran, without a new analysis:
 * moved items leave their card (failed ones stay), sizes are recomputed and a
 * card with nothing left disappears. A command recommendation disappears when
 * it ran without failures and stays as it was otherwise.
 */
export function afterApply(
  report: RecommendationsReport,
  applied: Recommendation,
  appliedPaths: readonly string[],
  result: RecommendationResult,
): RecommendationsReport {
  const failed = new Set(result.failures.map(f => f.path))
  let freed = 0
  const recommendations: Recommendation[] = []
  for (const r of report.recommendations) {
    if (r.id !== applied.id) {
      recommendations.push(r)
      continue
    }
    if (!isSelectable(r)) {
      if (result.failures.length === 0) freed += r.bytes
      else recommendations.push(r)
      continue
    }
    const moved = new Set(appliedPaths.filter(p => !failed.has(p)))
    const items = r.items.filter(i => !moved.has(i.path))
    const bytes = items.reduce((s, i) => s + i.bytes, 0)
    freed += r.bytes - bytes
    if (items.length > 0) recommendations.push({...r, items, bytes})
  }
  return {...report, recommendations, totalBytes: Math.max(0, report.totalBytes - freed)}
}

/**
 * Keeps the user's choices across a background refresh: items still present
 * keep their selected or unselected state, new items and new recommendations
 * start with their default selection.
 */
export function mergeSelection(
  previous: Readonly<Record<string, ReadonlySet<string>>>,
  previousRecs: readonly Recommendation[],
  fresh: readonly Recommendation[],
): Record<string, Set<string>> {
  const known = new Map(previousRecs.map(r => [r.id, new Set(r.items.map(i => i.path))]))
  const out: Record<string, Set<string>> = {}
  for (const r of fresh) {
    const seen = known.get(r.id)
    const chosen = previous[r.id]
    if (!seen || !chosen) {
      out[r.id] = initialSelection(r)
      continue
    }
    const defaults = initialSelection(r)
    out[r.id] = new Set(r.items.map(i => i.path).filter(p => (seen.has(p) ? chosen.has(p) : defaults.has(p))))
  }
  return out
}
