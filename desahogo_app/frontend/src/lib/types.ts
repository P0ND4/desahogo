// Mirrors of the Go structs exchanged with the backend.

export type CategoryID = string

export interface Category {
  id: CategoryID
  name: string
  description: string
  color: string
  reclaimable: boolean
}

export interface Item {
  path: string
  name: string
  bytes: number
  files: number
  isGroup: boolean
}

export interface CategoryUsage extends Category {
  bytes: number
  files: number
  topItems: Item[]
}

export interface Report {
  totalBytes: number
  totalFiles: number
  categories: CategoryUsage[]
  largestFiles: Item[]
}

export interface ScanResult {
  report: Report
  errors: number
  durationMs: number
  roots: string[]
}

export interface CategoryBytes {
  id: CategoryID
  bytes: number
}

export interface ScanProgress {
  files: number
  bytes: number
  errors: number
  currentPath: string
  done: boolean
  /** Running size per category, largest first. */
  categories: CategoryBytes[]
}

export interface Overview {
  diskTotal: number
  diskFree: number
  hasFullDiskAccess: boolean
  home: string
  categories: Category[]
}

export interface TargetPreview {
  id: string
  name: string
  description: string
  path: string
  bytes: number
  items: number
}

export interface CleanPreview {
  targets: TargetPreview[]
  totalBytes: number
}

export interface CleanFailure {
  path: string
  reason: string
}

export interface CleanResult {
  movedBytes: number
  movedItems: number
  failures: CleanFailure[]
}

export type RecommendationKind = 'command' | 'trash'

export type RecommendationReason =
  | '' | 'not_installed' | 'daemon_not_running' | 'nothing_to_clean' | 'no_permission' | 'no_snapshots' | 'timeout' | 'failed'

export interface RecommendationItem {
  path: string
  name: string
  bytes: number
  modifiedMs: number
}

export interface Recommendation {
  id: string
  kind: RecommendationKind | string
  /** Estimated bytes freed. Time Machine reports purgeableBytes instead. */
  bytes: number
  items: RecommendationItem[]
  /** Exact command lines a command recommendation runs. */
  commands: string[]
  permanent: boolean
  needsAdmin: boolean
  available: boolean
  /** False for informational recommendations (e.g. purgeable space without snapshots). */
  actionable: boolean
  reason: RecommendationReason | string
  detail: string
  snapshots: string[]
  purgeableBytes: number
}

export interface RecommendationsReport {
  recommendations: Recommendation[]
  totalBytes: number
  analyzedAtMs: number
}

export interface RecommendationResult {
  freedBytes: number
  items: number
  failures: CleanFailure[]
  ran: string[]
  usedAdmin: boolean
}
