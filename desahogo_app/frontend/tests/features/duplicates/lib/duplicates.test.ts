import {describe, expect, it} from 'vitest'
import type {DuplicateGroup, DuplicatesReport} from '../../../../src/shared/lib/types'
import {
  canTrash, defaultSelection, duplicateFraction, fileKind, hasClones, keepNewest, keepOldest, selectionTotals, splitPath,
  toggleCopy,
} from '../../../../src/features/duplicates/lib/duplicates'

const file = (path: string, modifiedMs: number, keep = false, bytes = 100) =>
  ({path, bytes, modifiedMs, keep, cloned: false})

const group = (id: string, files: ReturnType<typeof file>[]): DuplicateGroup =>
  ({id, bytes: files[0].bytes, wastedBytes: files[0].bytes * (files.length - 1), files, cloned: false})

const report: DuplicatesReport = {
  groups: [
    group('a', [file('/a/old', 1, true), file('/a/mid', 2), file('/a/new', 3)]),
    group('b', [file('/b/x', 5, false, 40), file('/b/y', 4, true, 40)]),
  ],
  totalWastedBytes: 240, filesExamined: 10, errors: 0, durationMs: 1, scannedAtMs: 1, cloneAware: true,
}

describe('defaultSelection', () => {
  it('selects every copy except the suggested one', () => {
    expect([...defaultSelection(report)].sort()).toEqual(['/a/mid', '/a/new', '/b/x'])
  })
})

describe('keepOldest / keepNewest', () => {
  it('keeps the oldest copy of each group', () => {
    expect([...keepOldest(report)].sort()).toEqual(['/a/mid', '/a/new', '/b/x'])
  })
  it('keeps the newest copy of each group', () => {
    expect([...keepNewest(report)].sort()).toEqual(['/a/mid', '/a/old', '/b/y'])
  })
})

describe('toggleCopy', () => {
  it('selects and deselects a copy', () => {
    const s = toggleCopy(report.groups[0], new Set(['/a/mid']), '/a/new')
    expect([...s].sort()).toEqual(['/a/mid', '/a/new'])
    expect([...toggleCopy(report.groups[0], s, '/a/mid')]).toEqual(['/a/new'])
  })
  it('never selects the last remaining copy of a group', () => {
    const s = new Set(['/a/mid', '/a/new'])
    expect(toggleCopy(report.groups[0], s, '/a/old')).toBe(s)
  })
})

describe('selectionTotals', () => {
  it('adds up the selected copies and counts the groups they touch', () => {
    expect(selectionTotals(report, new Set(['/a/mid', '/b/x']))).toEqual({files: 2, bytes: 140, groups: 2})
    expect(selectionTotals(report, new Set())).toEqual({files: 0, bytes: 0, groups: 0})
  })
  it('ignores paths that are not in the report', () => {
    expect(selectionTotals(report, new Set(['/elsewhere']))).toEqual({files: 0, bytes: 0, groups: 0})
  })
})

describe('canTrash', () => {
  it('needs a selection that keeps a copy of every group', () => {
    expect(canTrash(report, new Set())).toBe(false)
    expect(canTrash(report, new Set(['/b/x']))).toBe(true)
    expect(canTrash(report, new Set(['/b/x', '/b/y']))).toBe(false)
  })
})

describe('hasClones', () => {
  it('is true when any group shares blocks', () => {
    expect(hasClones(report)).toBe(false)
    expect(hasClones({...report, groups: [{...report.groups[0], cloned: true}]})).toBe(true)
  })
})

describe('duplicateFraction', () => {
  const p = {phase: 'hashing', filesExamined: 10, candidates: 4, compared: 1, bytesHashed: 25, bytesToHash: 100, currentPath: ''}
  it('follows hashed bytes while hashing and compared files while comparing', () => {
    expect(duplicateFraction(p)).toBe(0.25)
    expect(duplicateFraction({...p, phase: 'comparing', compared: 2})).toBe(0.5)
  })
  it('is unknown while listing and complete when done', () => {
    expect(duplicateFraction({...p, phase: 'listing'})).toBeNull()
    expect(duplicateFraction({...p, phase: 'done'})).toBe(1)
    expect(duplicateFraction({...p, bytesToHash: 0})).toBe(1)
  })
})

describe('fileKind', () => {
  it('maps extensions to a category look, case-insensitively', () => {
    expect(fileKind('/x/a.MOV')).toBe('videos')
    expect(fileKind('/x/IMG_1.heic')).toBe('photos')
    expect(fileKind('/x/song.mp3')).toBe('audio')
    expect(fileKind('/x/disk.iso')).toBe('archives')
    expect(fileKind('/x/lease.pdf')).toBe('documents')
    expect(fileKind('/x/noext')).toBe('other')
  })
})

describe('splitPath', () => {
  it('splits the name from its folder', () => {
    expect(splitPath('/Users/you/a.txt')).toEqual({name: 'a.txt', folder: '/Users/you'})
    expect(splitPath('/a.txt')).toEqual({name: 'a.txt', folder: '/'})
  })
})
