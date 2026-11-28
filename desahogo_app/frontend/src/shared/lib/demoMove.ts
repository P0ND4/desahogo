// Fictitious drives and a simulated verified move for the browser demo.
import type {ExternalVolume, MoveProgress, MoveResult} from './types'

const GB = 1e9

export const demoVolumes: ExternalVolume[] = [
  {name: 'Samsung T7', mount: '/Volumes/Samsung T7', fsType: 'exfat', totalBytes: 1000 * GB, freeBytes: 612 * GB,
    network: false, warnings: ['no_mac_metadata']},
  {name: 'Archive HDD', mount: '/Volumes/Archive HDD', fsType: 'apfs', totalBytes: 2000 * GB, freeBytes: 214 * GB,
    network: false, warnings: []},
  {name: 'USB STICK', mount: '/Volumes/USB STICK', fsType: 'msdos', totalBytes: 32 * GB, freeBytes: 3.1 * GB,
    network: false, warnings: ['no_large_files', 'no_mac_metadata']},
]

/** Progress after `fraction` (0..1) of a move of `total` bytes. */
export function demoMoveProgress(paths: string[], total: number, fraction: number): MoveProgress {
  const done = Math.min(1, Math.max(0, fraction))
  const index = Math.min(paths.length - 1, Math.floor(done * paths.length))
  return {
    phase: done >= 1 ? 'done' : 'copying', itemIndex: index, itemCount: paths.length, bytesTotal: total,
    bytesCopied: Math.round(total * Math.min(1, done * 1.25)), bytesVerified: Math.round(total * done),
    currentPath: done >= 1 ? '' : paths[index] ?? '',
  }
}

export function demoMoveResult(paths: string[], bytesOf: (path: string) => number, mount: string): MoveResult {
  const moved = paths.map(p => ({source: p, destination: `${mount}/${p.split('/').pop()}`, bytes: bytesOf(p), files: 1}))
  return {volume: mount, moved, movedBytes: moved.reduce((s, m) => s + m.bytes, 0), failures: [], warnings: []}
}
