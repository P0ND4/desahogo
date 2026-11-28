import {describe, expect, it} from 'vitest'
import type {SpaceFolder} from '../../../../src/shared/lib/types'
import {breadcrumbs, forgetChild, isTrashable, parentPath, shareOfParent, tileLabel} from '../../../../src/features/space-map/lib/spacemap'
import {demoExploreFolder} from '../../../../src/shared/lib/demo'

const folder: SpaceFolder = {
  path: '/Users/you/Movies', name: 'Movies', bytes: 1000, files: 10,
  children: [
    {path: '/Users/you/Movies/trip', name: 'trip', kind: 'folder', bytes: 700, files: 6, items: 1, category: 'videos', color: '#1E8E3E'},
    {path: '/Users/you/Movies', name: '', kind: 'files', bytes: 200, files: 3, items: 1, category: 'videos', color: '#1E8E3E'},
    {path: '', name: '', kind: 'other', bytes: 100, files: 1, items: 4, category: 'other', color: '#3C4043'},
  ],
}

describe('parentPath', () => {
  it('goes one folder up and stops at the root', () => {
    expect(parentPath('/Users/you/Movies')).toBe('/Users/you')
    expect(parentPath('/Users')).toBe('/')
    expect(parentPath('/')).toBeNull()
    expect(parentPath('/Users/you/')).toBe('/Users')
  })
})

describe('breadcrumbs', () => {
  it('lists every folder from the root to the path', () => {
    expect(breadcrumbs('/Users/you/Movies', '/Users/you')).toEqual([
      {path: '/', name: '', isRoot: true, isHome: false},
      {path: '/Users', name: 'Users', isRoot: false, isHome: false},
      {path: '/Users/you', name: 'you', isRoot: false, isHome: true},
      {path: '/Users/you/Movies', name: 'Movies', isRoot: false, isHome: false},
    ])
  })
  it('has only the root for the root', () => {
    expect(breadcrumbs('/', '/Users/you')).toEqual([{path: '/', name: '', isRoot: true, isHome: false}])
  })
  it('ignores repeated and trailing slashes', () => {
    expect(breadcrumbs('//Users//you/', '').map(c => c.path)).toEqual(['/', '/Users', '/Users/you'])
  })
})

describe('shareOfParent', () => {
  it('is the fraction of the folder an item takes', () => {
    expect(shareOfParent(folder.children[0], folder)).toBeCloseTo(0.7)
    expect(shareOfParent(folder.children[0], {...folder, bytes: 0})).toBe(0)
  })
})

describe('tileLabel', () => {
  it('shows name and size on big tiles, only the name on medium ones, nothing on tiny ones', () => {
    expect(tileLabel(160, 80)).toBe('full')
    expect(tileLabel(60, 24)).toBe('name')
    expect(tileLabel(30, 60)).toBe('none')
    expect(tileLabel(200, 12)).toBe('none')
  })
})

describe('isTrashable', () => {
  it('only allows real folders', () => {
    expect(isTrashable(folder.children[0])).toBe(true)
    expect(isTrashable(folder.children[1])).toBe(false)
    expect(isTrashable(folder.children[2])).toBe(false)
  })
})

describe('forgetChild', () => {
  it('removes a trashed folder and subtracts it from the current folder', () => {
    const next = forgetChild(folder, '/Users/you/Movies/trip')
    expect(next.children.map(c => c.kind)).toEqual(['files', 'other'])
    expect(next.bytes).toBe(300)
    expect(next.files).toBe(4)
    expect(folder.children).toHaveLength(3)
  })
  it('leaves the folder untouched for an unknown path', () => {
    expect(forgetChild(folder, '/nope')).toBe(folder)
  })
})

describe('demo space map', () => {
  it('is a deep, coherent tree under /Users/you', () => {
    const root = demoExploreFolder('/')
    expect(root.children.reduce((s, c) => s + c.bytes, 0)).toBe(root.bytes)
    let path = '/Users/you/Library/Containers/com.docker.docker'
    const deep = demoExploreFolder(path)
    expect(deep.bytes).toBeGreaterThan(0)
    for (path of ['/Users/you', '/Users/you/Library', '/Users/you/code']) {
      const f = demoExploreFolder(path)
      expect(f.children.reduce((s, c) => s + c.bytes, 0)).toBe(f.bytes)
      f.children.filter(c => c.kind === 'folder').forEach(c => expect(c.path.startsWith(`${path}/`)).toBe(true))
    }
    expect(() => demoExploreFolder('/nope')).toThrow(/not in the space map/)
  })
  it('groups many small folders in an "other" bucket', () => {
    const f = demoExploreFolder('/Users/you/Library/Application Support')
    expect(f.children.length).toBeLessThanOrEqual(80)
    expect(f.children.at(-1)?.kind).toBe('other')
  })
})
