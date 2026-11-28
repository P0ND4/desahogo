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
  | '' | 'not_installed' | 'daemon_not_running' | 'server_not_running' | 'nothing_to_clean' | 'no_permission'
  | 'no_snapshots' | 'timeout' | 'failed'

/** Codes explaining something about one item. */
export type RecommendationNote = '' | 'newest_runtime' | 'emulator' | 'redownload' | 'app_running'

export interface RecommendationItem {
  /** A path, or an identifier for items removed by a command (runtime id, model name). */
  path: string
  name: string
  bytes: number
  modifiedMs: number
  /** Related items share a group: a project folder, a tool or an app. */
  group?: string
  /** When the item (or its project) was last used, if known. */
  lastUsedMs?: number
  /** Exact command that removes this item, for per-item commands. */
  command?: string
  /** Starts unselected: the user opts in. */
  deselected?: boolean
  note?: RecommendationNote | string
}

export interface Recommendation {
  id: string
  kind: RecommendationKind | string
  /** Estimated bytes freed. Time Machine reports purgeableBytes instead. */
  bytes: number
  items: RecommendationItem[]
  /** Exact command lines a command recommendation runs. */
  commands: string[]
  /** The action applies only to the selected items (always true for Trash recommendations). */
  selectable?: boolean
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

export type DuplicatePhase = 'listing' | 'comparing' | 'hashing' | 'done'

export interface DuplicateProgress {
  phase: DuplicatePhase | string
  /** Files of at least 1 MB found so far. */
  filesExamined: number
  /** Files the current phase compares, and how many it already finished. */
  candidates: number
  compared: number
  bytesHashed: number
  bytesToHash: number
  currentPath: string
}

export interface DuplicateFile {
  path: string
  bytes: number
  modifiedMs: number
  /** Suggested copy to keep (default selection only). */
  keep: boolean
  /** Shares blocks with an APFS clone: trashing it frees less than its size. */
  cloned: boolean
}

export interface DuplicateGroup {
  id: string
  /** Size of each copy. */
  bytes: number
  wastedBytes: number
  files: DuplicateFile[]
  cloned: boolean
}

export interface DuplicatesReport {
  groups: DuplicateGroup[]
  totalWastedBytes: number
  filesExamined: number
  errors: number
  durationMs: number
  scannedAtMs: number
  cloneAware: boolean
}

export interface DuplicatesTrashResult {
  movedBytes: number
  movedItems: number
  failures: CleanFailure[]
  /** The scan result without the moved copies. */
  report: DuplicatesReport
}

export interface InstalledApp {
  path: string
  name: string
  bundleId: string
  version: string
  /** Bundle size on disk, or -1 until measured. */
  bytes: number
  /** Last time the app was opened (Unix ms), or 0 when unknown. */
  lastUsedMs: number
  running: boolean
  /** False when the safety guard does not allow moving the bundle to the Trash. */
  removable: boolean
}

export type LeftoverKind =
  | 'support' | 'caches' | 'preferences' | 'containers' | 'groupContainers' | 'savedState' | 'webData' | 'logs'
  | 'launchAgents'

/** How a leftover was tied to its app: by bundle ID, or only by the app's name (a possible leftover). */
export type LeftoverMatch = 'bundleId' | 'name'

export interface AppLeftover {
  path: string
  kind: LeftoverKind | string
  bytes: number
  /** Missing means a bundle ID match. */
  matchedBy?: LeftoverMatch | string
}

export interface AppDetail {
  app: InstalledApp
  leftovers: AppLeftover[]
  /** Bundle plus every leftover. */
  totalBytes: number
}

export interface UninstallResult {
  appMoved: boolean
  movedBytes: number
  movedItems: number
  failures: CleanFailure[]
}

/** What a tile of the space map stands for. */
export type SpaceItemKind = 'folder' | 'files' | 'other'

export interface SpaceItem {
  /** Folder path; the parent folder for 'files'; empty for 'other'. */
  path: string
  name: string
  kind: SpaceItemKind
  bytes: number
  files: number
  /** How many entries an 'other' bucket groups (1 otherwise). */
  items: number
  category: CategoryID
  color: string
}

export interface SpaceFolder {
  path: string
  name: string
  bytes: number
  files: number
  children: SpaceItem[]
}

/** Menu bar and low-space alert preferences, saved by the backend. */
export interface Settings {
  /** Alert threshold in decimal gigabytes, 1–100. */
  thresholdGB: number
  alertsEnabled: boolean
  showInMenuBar: boolean
  /** Closing the window hides the app instead of quitting it. */
  keepInMenuBar: boolean
  /** Starts the app hidden in the menu bar at login. */
  openAtLogin: boolean
  autoClean: AutoCleanSettings
}

export type AutoCleanFrequency = 'daily' | 'weekly' | 'monthly'

/** Schedule and sources of the automatic cleanup (Go domain.AutoCleanSettings). */
export interface AutoCleanSettings {
  enabled: boolean
  frequency: AutoCleanFrequency
  /** Weekly runs: 0 is Sunday. */
  weekday: number
  /** Monthly runs: day of the month, 1–28. */
  day: number
  hour: number
  minute: number
  /** Selected source IDs; the backend drops anything not in its safe list. */
  sources: string[]
}

/** A source the automatic cleanup may clean; all of them go to the Trash. */
export interface AutoCleanSource {
  id: string
  kind: 'quick_clean' | 'recommendation'
  default: boolean
}

export interface AutoCleanSourceResult {
  id: string
  freedBytes: number
  items: number
  failures: number
  /** Reason code when the source did not run. */
  skipped: string
}

export interface AutoCleanRun {
  atMs: number
  trigger: 'scheduled' | 'manual'
  freedBytes: number
  items: number
  failures: number
  sources: AutoCleanSourceResult[]
}

export interface AutoCleanStatus {
  enabled: boolean
  running: boolean
  /** 0 while disabled. */
  nextRunMs: number
  lastRunMs: number
  /** Newest first. */
  runs: AutoCleanRun[]
  sources: AutoCleanSource[]
}

/** Header of a scan snapshot kept by the history (Go domain.SnapshotSummary). */
export interface SnapshotSummary {
  id: string
  /** RFC 3339 time. */
  takenAt: string
  diskTotal: number
  diskFree: number
  scannedBytes: number
  scannedFiles: number
}

/** One reading of the startup disk's free space. */
export interface FreeSample {
  /** RFC 3339 time. */
  at: string
  free: number
  total: number
}

export interface HistoryOverview {
  /** Recorded scans, oldest first. */
  snapshots: SnapshotSummary[]
  /** Free space readings, oldest first. */
  samples: FreeSample[]
  defaultFromId: string
  home: string
}

export type FolderStatus = 'grew' | 'shrank' | 'appeared' | 'disappeared'

export interface FolderDelta {
  path: string
  /** Path with the home folder shown as "~". */
  display: string
  before: number
  after: number
  delta: number
  status: FolderStatus
}

export interface CategoryDelta {
  category: CategoryID
  color: string
  before: number
  after: number
  delta: number
}

export interface GrowthReport {
  from: SnapshotSummary
  to: SnapshotSummary
  days: number
  freeDelta: number
  scannedDelta: number
  categories: CategoryDelta[]
  /** Largest growth first. */
  grew: FolderDelta[]
  /** Largest decrease first. */
  shrank: FolderDelta[]
}

/** A connected drive files can be moved to (domain.Volume). */
export interface ExternalVolume {
  name: string
  mount: string
  fsType: string
  totalBytes: number
  freeBytes: number
  network: boolean
  /** 'no_large_files' (FAT32), 'no_mac_metadata' (exFAT, FAT32) or 'network'. */
  warnings: string[]
}

export type MovePhase = 'checking' | 'copying' | 'done'

export interface MoveProgress {
  phase: MovePhase | string
  itemIndex: number
  itemCount: number
  bytesTotal: number
  bytesCopied: number
  bytesVerified: number
  currentPath: string
}

export interface MovedItem {
  source: string
  destination: string
  bytes: number
  files: number
}

export interface MoveFailure {
  path: string
  reason: string
  /** Set when the verified copy exists but the original could not go to the Trash. */
  destination: string
}

export interface MoveResult {
  volume: string
  moved: MovedItem[]
  movedBytes: number
  failures: MoveFailure[]
  warnings: CleanFailure[]
}
