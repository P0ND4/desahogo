// Pure helpers for the Duplicates section. No React here.
import type {DuplicateFile, DuplicateGroup, DuplicateProgress, DuplicatesReport} from '../../../shared/lib/types'

/** Every copy except the one the backend suggests keeping. */
export function defaultSelection(report: DuplicatesReport): Set<string> {
  return selectAllBut(report, g => g.files.find(f => f.keep) ?? g.files[0])
}

/** Keeps the oldest copy of each group (ties: shortest path). */
export function keepOldest(report: DuplicatesReport): Set<string> {
  return selectAllBut(report, g => pick(g.files, (a, b) => a.modifiedMs - b.modifiedMs))
}

/** Keeps the newest copy of each group (ties: shortest path). */
export function keepNewest(report: DuplicatesReport): Set<string> {
  return selectAllBut(report, g => pick(g.files, (a, b) => b.modifiedMs - a.modifiedMs))
}

function pick(files: DuplicateFile[], byDate: (a: DuplicateFile, b: DuplicateFile) => number): DuplicateFile {
  return [...files].sort((a, b) => byDate(a, b) || a.path.length - b.path.length || a.path.localeCompare(b.path))[0]
}

function selectAllBut(report: DuplicatesReport, keeper: (g: DuplicateGroup) => DuplicateFile): Set<string> {
  const out = new Set<string>()
  for (const g of report.groups) {
    const keep = keeper(g)
    for (const f of g.files) if (f !== keep) out.add(f.path)
  }
  return out
}

/** Toggles one copy. Selecting the last unselected copy of a group is refused (same set returned). */
export function toggleCopy(group: DuplicateGroup, selected: ReadonlySet<string>, path: string): ReadonlySet<string> {
  const next = new Set(selected)
  if (next.has(path)) {
    next.delete(path)
    return next
  }
  const kept = group.files.filter(f => !selected.has(f.path) && f.path !== path).length
  if (kept === 0) return selected
  next.add(path)
  return next
}

export interface SelectionTotals {
  files: number
  bytes: number
  groups: number
}

export function selectionTotals(report: DuplicatesReport, selected: ReadonlySet<string>): SelectionTotals {
  const out = {files: 0, bytes: 0, groups: 0}
  for (const g of report.groups) {
    const chosen = g.files.filter(f => selected.has(f.path))
    if (chosen.length === 0) continue
    out.groups++
    out.files += chosen.length
    out.bytes += chosen.reduce((s, f) => s + f.bytes, 0)
  }
  return out
}

/** True when something is selected and every group keeps at least one copy. */
export function canTrash(report: DuplicatesReport, selected: ReadonlySet<string>): boolean {
  let any = false
  for (const g of report.groups) {
    const chosen = g.files.filter(f => selected.has(f.path)).length
    if (chosen === g.files.length) return false
    any ||= chosen > 0
  }
  return any
}

/** The selected paths, in report order. */
export function selectedPaths(report: DuplicatesReport, selected: ReadonlySet<string>): string[] {
  return report.groups.flatMap(g => g.files.filter(f => selected.has(f.path)).map(f => f.path))
}

export const hasClones = (report: DuplicatesReport) => report.groups.some(g => g.cloned)

/** Progress of the current phase from 0 to 1, or null when it cannot be known (listing). */
export function duplicateFraction(p: DuplicateProgress): number | null {
  switch (p.phase) {
    case 'listing':
      return null
    case 'comparing':
      return p.candidates > 0 ? Math.min(1, p.compared / p.candidates) : 1
    case 'hashing':
      return p.bytesToHash > 0 ? Math.min(1, p.bytesHashed / p.bytesToHash) : 1
    default:
      return 1
  }
}

/** File name and its folder, for compact rows. */
export function splitPath(path: string): {name: string, folder: string} {
  const i = path.lastIndexOf('/')
  return i < 0 ? {name: path, folder: ''} : {name: path.slice(i + 1), folder: path.slice(0, i) || '/'}
}

export type FileKind = 'videos' | 'photos' | 'audio' | 'archives' | 'documents' | 'other'

const KINDS: Record<Exclude<FileKind, 'other'>, string[]> = {
  videos: ['mov', 'mp4', 'm4v', 'mkv', 'avi', 'webm', 'mts'],
  photos: ['jpg', 'jpeg', 'png', 'heic', 'heif', 'gif', 'tif', 'tiff', 'raw', 'cr2', 'cr3', 'nef', 'arw', 'dng', 'psd', 'webp'],
  audio: ['mp3', 'm4a', 'wav', 'aiff', 'aif', 'flac', 'aac', 'ogg'],
  archives: ['zip', 'dmg', 'iso', 'pkg', 'xip', 'tar', 'gz', 'tgz', '7z', 'rar', 'ipa', 'apk'],
  documents: ['pdf', 'doc', 'docx', 'xls', 'xlsx', 'ppt', 'pptx', 'key', 'pages', 'numbers', 'txt', 'csv', 'epub'],
}

/** Category look of a file by its extension, used for row icons and colors. */
export function fileKind(path: string): FileKind {
  const name = path.slice(path.lastIndexOf('/') + 1)
  const dot = name.lastIndexOf('.')
  if (dot <= 0) return 'other'
  const ext = name.slice(dot + 1).toLowerCase()
  for (const [kind, exts] of Object.entries(KINDS)) if (exts.includes(ext)) return kind as FileKind
  return 'other'
}
