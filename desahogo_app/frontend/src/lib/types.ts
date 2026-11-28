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
