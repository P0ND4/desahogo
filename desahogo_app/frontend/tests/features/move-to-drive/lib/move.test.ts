import {describe, expect, it} from 'vitest'
import {
  FAT_MAX_FILE_BYTES, canMoveToDrive, moveErrorKey, moveFraction, moveTotals, spaceNeeded, usedFraction, volumeBlock,
} from '../../../../src/features/move-to-drive/lib/move'
import type {ExternalVolume, MoveProgress} from '../../../../src/shared/lib/types'

const GiB = 1024 ** 3
const MiB = 1024 ** 2

const t7: ExternalVolume = {
  name: 'Samsung T7', mount: '/Volumes/Samsung T7', fsType: 'exfat', totalBytes: 1000 * GiB, freeBytes: 600 * GiB,
  network: false, warnings: ['no_mac_metadata'],
}

describe('spaceNeeded', () => {
  it('adds 5% for large moves, like the backend', () => {
    expect(spaceNeeded(100 * GiB)).toBe(105 * GiB)
  })
  it('keeps at least 256 MB of margin', () => {
    expect(spaceNeeded(MiB)).toBe(257 * MiB)
  })
})

describe('volumeBlock', () => {
  it('allows a move that fits', () => {
    expect(volumeBlock(t7, {bytes: 10 * GiB, largestFile: 10 * GiB})).toBeNull()
  })
  it('blocks a move without enough free space including the margin', () => {
    expect(volumeBlock({...t7, freeBytes: 10 * GiB}, {bytes: 10 * GiB, largestFile: 0})).toBe('space')
  })
  it('blocks files of 4 GB or more on FAT32', () => {
    const fat = {...t7, fsType: 'msdos', warnings: ['no_large_files', 'no_mac_metadata']}
    expect(volumeBlock(fat, {bytes: 5 * GiB, largestFile: FAT_MAX_FILE_BYTES + 1})).toBe('tooLarge')
    expect(volumeBlock(fat, {bytes: 3 * GiB, largestFile: 3 * GiB})).toBeNull()
  })
})

describe('moveTotals', () => {
  it('sums sizes and takes the largest single file (folders do not count as files)', () => {
    expect(moveTotals([
      {path: '/a', name: 'a', bytes: 5, isFolder: false},
      {path: '/b', name: 'b', bytes: 50, isFolder: true},
      {path: '/c', name: 'c', bytes: 7, isFolder: false},
    ])).toEqual({bytes: 62, count: 3, largestFile: 7})
  })
})

describe('usedFraction', () => {
  it('is the used share of the drive', () => {
    expect(usedFraction(t7)).toBeCloseTo(0.4)
  })
  it('is 0 for an unknown capacity', () => {
    expect(usedFraction({...t7, totalBytes: 0})).toBe(0)
  })
})

describe('moveFraction', () => {
  const p: MoveProgress = {phase: 'copying', itemIndex: 0, itemCount: 1, bytesTotal: 100, bytesCopied: 100, bytesVerified: 50, currentPath: ''}
  it('weighs copying and verifying equally', () => {
    expect(moveFraction(p)).toBe(0.75)
  })
  it('is complete when done', () => {
    expect(moveFraction({...p, phase: 'done', bytesTotal: 0, bytesCopied: 0, bytesVerified: 0})).toBe(1)
  })
  it('never goes past 1', () => {
    expect(moveFraction({...p, bytesCopied: 300, bytesVerified: 300})).toBe(1)
  })
})

describe('canMoveToDrive', () => {
  it('offers items inside the home folder only', () => {
    expect(canMoveToDrive('/Users/you/Movies/a.mov', '/Users/you')).toBe(true)
    expect(canMoveToDrive('/private/var/vm/swapfile0', '/Users/you')).toBe(false)
    expect(canMoveToDrive('/Users/you', '/Users/you')).toBe(false)
    expect(canMoveToDrive('/Users/yours/a', '/Users/you')).toBe(false)
    expect(canMoveToDrive('/Users/you/a', '')).toBe(false)
  })
})

describe('moveErrorKey', () => {
  it('maps backend errors to messages', () => {
    expect(moveErrorKey('not enough free space on the drive: 1 bytes needed')).toBe('move.errors.space')
    expect(moveErrorKey("a file is too large for the drive's file system (4 GB limit)")).toBe('move.errors.tooLarge')
    expect(moveErrorKey('the drive is not connected or cannot be written to: /Volumes/X')).toBe('move.errors.volume')
    expect(moveErrorKey('the items to move and the destination overlap: /a')).toBe('move.errors.overlap')
    expect(moveErrorKey('a move to an external drive is already running')).toBe('move.errors.running')
    expect(moveErrorKey('path is protected and cannot be moved to the Trash: /x')).toBe('errors.protected')
    expect(moveErrorKey('disk on fire')).toBeNull()
  })
})
