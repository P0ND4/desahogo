// Pure helpers of the "Move to external drive" action. No React here.
// The backend repeats every check; these only explain choices before starting.
import type {ExternalVolume, MoveProgress} from '../../../shared/lib/types'

/** Something the user picked to move. */
export interface MoveCandidate {
  path: string
  name: string
  bytes: number
  isFolder: boolean
}

const MIN_MARGIN_BYTES = 256 * 1024 * 1024

/** Largest file FAT32 holds. */
export const FAT_MAX_FILE_BYTES = 4 * 1024 ** 3 - 1

/** Free space a move needs: its bytes plus 5% (at least 256 MB), as the backend checks. */
export function spaceNeeded(bytes: number): number {
  return bytes + Math.max(Math.floor(bytes / 20), MIN_MARGIN_BYTES)
}

export interface MoveTotals {
  bytes: number
  count: number
  /** Largest selected file; folders are measured by the backend. */
  largestFile: number
}

export function moveTotals(items: MoveCandidate[]): MoveTotals {
  return {
    bytes: items.reduce((s, i) => s + i.bytes, 0),
    count: items.length,
    largestFile: items.reduce((m, i) => (i.isFolder ? m : Math.max(m, i.bytes)), 0),
  }
}

export type VolumeBlock = 'space' | 'tooLarge' | null

/** Why a drive cannot take the selection, or null when it can. */
export function volumeBlock(v: ExternalVolume, totals: Pick<MoveTotals, 'bytes' | 'largestFile'>): VolumeBlock {
  if (v.warnings.includes('no_large_files') && totals.largestFile > FAT_MAX_FILE_BYTES) return 'tooLarge'
  if (spaceNeeded(totals.bytes) > v.freeBytes) return 'space'
  return null
}

/** Used share of a drive, 0..1. */
export function usedFraction(v: ExternalVolume): number {
  if (v.totalBytes <= 0) return 0
  return Math.min(1, Math.max(0, (v.totalBytes - v.freeBytes) / v.totalBytes))
}

/** Overall progress, 0..1: copying and verifying weigh the same. */
export function moveFraction(p: MoveProgress): number {
  if (p.phase === 'done') return 1
  if (p.bytesTotal <= 0) return 0
  return Math.min(1, (p.bytesCopied + p.bytesVerified) / (2 * p.bytesTotal))
}

/** Only items inside the home folder can move (the backend applies the full Trash guard). */
export function canMoveToDrive(path: string, home: string): boolean {
  return !!home && path.startsWith(home + '/') && path.length > home.length + 1
}

/** Message key for a backend error, or null to show it as is. */
export function moveErrorKey(raw: string): string | null {
  if (/not enough free space/i.test(raw)) return 'move.errors.space'
  if (/too large/i.test(raw)) return 'move.errors.tooLarge'
  if (/not connected|cannot be written/i.test(raw)) return 'move.errors.volume'
  if (/overlap/i.test(raw)) return 'move.errors.overlap'
  if (/already running/i.test(raw)) return 'move.errors.running'
  if (/protected/i.test(raw)) return 'errors.protected'
  return null
}
