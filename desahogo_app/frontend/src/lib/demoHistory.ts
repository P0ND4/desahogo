// Fictitious 60-day history for the browser demo: hourly free space samples, a dozen scan
// snapshots and growth comparisons between any two of them.
import type {CategoryDelta, FolderDelta, FolderStatus, FreeSample, GrowthReport, HistoryOverview, SnapshotSummary} from './types'

const HOME = '/Users/you'
const GB = 1e9
const DAY = 86_400_000
const TOTAL = 245 * GB
/** Must match demoOverview.diskFree so the History and Overview agree. */
const FREE_NOW = 18.4 * GB
/** A cleanup 21 days ago freed about 9 GB. */
const CLEANUP_DAYS_AGO = 21

interface DemoFolder {
  path: string
  category: string
  /** Size in GB a given number of days ago (0 = gone). */
  gb: (daysAgo: number) => number
}

const cleanedAfter = (daysAgo: number, before: number, after: number) => (daysAgo > CLEANUP_DAYS_AGO ? before : after)

const FOLDERS: DemoFolder[] = [
  {path: `${HOME}/Library/Containers/com.docker.docker`, category: 'developer', gb: d => 31 - 0.45 * d},
  {path: `${HOME}/Library/Caches`, category: 'caches',
    gb: d => cleanedAfter(d, 9.8 - 0.1 * (d - CLEANUP_DAYS_AGO), 2.6 + 0.22 * (CLEANUP_DAYS_AGO - d))},
  {path: `${HOME}/Library/Developer/Xcode/DerivedData`, category: 'developer',
    gb: d => cleanedAfter(d, 11.2 - 0.12 * (d - CLEANUP_DAYS_AGO), 1.4 + 0.18 * (CLEANUP_DAYS_AGO - d))},
  {path: `${HOME}/.ollama/models`, category: 'developer', gb: d => (d > 5 ? 4.7 : 9.4)},
  {path: `${HOME}/Movies/Screen Recordings`, category: 'videos', gb: d => (d > 10 ? 0 : 3.4 - 0.1 * d)},
  {path: `${HOME}/Downloads`, category: 'downloads', gb: d => 6.3 - 0.06 * d},
  {path: `${HOME}/Projects/web-app/node_modules`, category: 'developer', gb: d => 1.9 - 0.012 * d},
  {path: `${HOME}/Library/Application Support/Slack`, category: 'app_data', gb: d => 1.6 - 0.008 * d},
  {path: `${HOME}/Desktop/old-backup`, category: 'backups', gb: d => (d > 12 ? 6.2 : 0)},
  {path: `${HOME}/Library/Mobile Documents`, category: 'documents', gb: () => 5.2},
]

/** Free space in bytes `daysAgo` days before now: a slow decline, a daily wiggle and one cleanup. */
function freeAt(daysAgo: number): number {
  const trend = 0.62 * daysAgo - (daysAgo > CLEANUP_DAYS_AGO ? 9 : 0)
  const wiggle = 0.35 * Math.sin(daysAgo * Math.PI * 2) + 0.2 * Math.sin(daysAgo * 1.7)
  return Math.max(1, FREE_NOW + (trend + (daysAgo === 0 ? 0 : wiggle)) * GB)
}

const SNAPSHOT_DAYS_AGO = [58, 51, 44, 37, 30, 23, 20, 14, 9, 7, 3, 0]

const idFor = (ms: number) => new Date(ms).toISOString().replace(/[-:]/g, '').replace('.', '')

function summaryAt(now: number, daysAgo: number): SnapshotSummary {
  const at = now - daysAgo * DAY
  return {
    id: idFor(at), takenAt: new Date(at).toISOString(), diskTotal: TOTAL, diskFree: freeAt(daysAgo),
    scannedBytes: TOTAL - freeAt(daysAgo), scannedFiles: 1_400_000 - daysAgo * 1500,
  }
}

const nowHour = () => Math.floor(Date.now() / 3_600_000) * 3_600_000

/** History overview; `empty` keeps a single scan and one day of samples. */
export function demoHistory(empty = false): HistoryOverview {
  const now = nowHour()
  const hours = empty ? 24 : 60 * 24
  const samples: FreeSample[] = []
  for (let h = hours; h >= 0; h--) {
    samples.push({at: new Date(now - h * 3_600_000).toISOString(), free: Math.round(freeAt(h / 24)), total: TOTAL})
  }
  const snapshots = (empty ? [0] : SNAPSHOT_DAYS_AGO).map(d => summaryAt(now, d))
  const week = snapshots.filter(s => now - Date.parse(s.takenAt) >= 7 * DAY).pop() ?? snapshots[0]
  return {snapshots, samples, defaultFromId: snapshots.length > 1 ? week.id : '', home: HOME}
}

const display = (p: string) => (p.startsWith(HOME + '/') ? '~' + p.slice(HOME.length) : p)
const bytes = (gb: number) => Math.round(Math.max(0, gb) * GB)

/** What changed between two demo snapshots (IDs from demoHistory). */
export function demoCompare(fromId: string, toId: string): GrowthReport {
  const now = nowHour()
  const all = SNAPSHOT_DAYS_AGO.map(d => ({d, s: summaryAt(now, d)}))
  const to = all.find(x => x.s.id === toId) ?? all[all.length - 1]
  const from = all.find(x => x.s.id === fromId) ?? all[0]
  const folders: FolderDelta[] = FOLDERS.map(f => {
    const before = bytes(f.gb(from.d))
    const after = bytes(f.gb(to.d))
    const status: FolderStatus = before === 0 ? 'appeared' : after === 0 ? 'disappeared' : after >= before ? 'grew' : 'shrank'
    return {path: f.path, display: display(f.path), before, after, delta: after - before, status}
  }).filter(f => Math.abs(f.delta) >= 0.1 * GB)
  const byCategory = new Map<string, CategoryDelta>()
  // Same colors as the Go categories.
  const colors: Record<string, string> = {
    developer: '#D96570', caches: '#9B72CB', videos: '#1E8E3E', downloads: '#F2A65A', app_data: '#7B8CDE',
    backups: '#F6C85F', documents: '#8AB4F8',
  }
  for (const f of FOLDERS) {
    const c = byCategory.get(f.category) ?? {category: f.category, color: colors[f.category] ?? '#9AA0A6', before: 0, after: 0, delta: 0}
    c.before += bytes(f.gb(from.d))
    c.after += bytes(f.gb(to.d))
    c.delta = c.after - c.before
    byCategory.set(f.category, c)
  }
  return {
    from: from.s, to: to.s, days: from.d - to.d,
    freeDelta: to.s.diskFree - from.s.diskFree, scannedDelta: to.s.scannedBytes - from.s.scannedBytes,
    categories: [...byCategory.values()].filter(c => c.delta !== 0).sort((a, b) => Math.abs(b.delta) - Math.abs(a.delta)),
    grew: folders.filter(f => f.delta > 0).sort((a, b) => b.delta - a.delta),
    shrank: folders.filter(f => f.delta < 0).sort((a, b) => a.delta - b.delta),
  }
}
