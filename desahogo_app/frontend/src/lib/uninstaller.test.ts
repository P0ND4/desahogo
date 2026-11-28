import {describe, expect, it} from 'vitest'
import type {AppDetail, InstalledApp} from './types'
import {
  appColor, appMonogram, filterApps, measuredTotal, selectedLeftovers, sortApps, toggleLeftover, uninstallTotals,
  withSizes,
} from './uninstaller'

const app = (name: string, bytes: number, lastUsedMs: number, bundleId = `com.example.${name.replace(/\W/g, '')}`): InstalledApp =>
  ({path: `/Applications/${name}.app`, name, bundleId, version: '1.0', bytes, lastUsedMs, running: false, removable: true})

const apps = [app('Zeta', 300, 10), app('alpha', 100, 0), app('Émile', -1, 50), app('Beta', 300, 5)]

describe('sortApps', () => {
  it('sorts by size, largest first, unmeasured last and ties by name', () => {
    expect(sortApps(apps, 'size').map(a => a.name)).toEqual(['Beta', 'Zeta', 'alpha', 'Émile'])
  })
  it('sorts by name ignoring case and accents', () => {
    expect(sortApps(apps, 'name').map(a => a.name)).toEqual(['alpha', 'Beta', 'Émile', 'Zeta'])
  })
  it('sorts by last use, least recently used first, never opened before everything', () => {
    expect(sortApps(apps, 'lastUsed').map(a => a.name)).toEqual(['alpha', 'Beta', 'Zeta', 'Émile'])
  })
  it('does not mutate its input', () => {
    const copy = [...apps]
    sortApps(apps, 'name')
    expect(apps).toEqual(copy)
  })
})

describe('filterApps', () => {
  it('matches the name or bundle ID, ignoring case and accents', () => {
    expect(filterApps(apps, 'emi').map(a => a.name)).toEqual(['Émile'])
    expect(filterApps(apps, 'COM.EXAMPLE.ZETA').map(a => a.name)).toEqual(['Zeta'])
  })
  it('returns everything for a blank query', () => {
    expect(filterApps(apps, '  ')).toHaveLength(4)
  })
})

describe('sizes and totals', () => {
  it('applies measured sizes by path', () => {
    const got = withSizes(apps, {'/Applications/Émile.app': 42})
    expect(got.find(a => a.name === 'Émile')!.bytes).toBe(42)
    expect(got.find(a => a.name === 'Zeta')!.bytes).toBe(300)
  })
  it('adds only measured apps', () => {
    expect(measuredTotal(apps)).toBe(700)
  })

  const detail: AppDetail = {
    app: app('Zeta', 300, 10),
    leftovers: [
      {path: '/Users/you/Library/Caches/com.example.Zeta', kind: 'caches', bytes: 50},
      {path: '/Users/you/Library/Preferences/com.example.Zeta.plist', kind: 'preferences', bytes: 4},
    ],
    totalBytes: 354,
  }

  it('counts the bundle plus the selected leftovers', () => {
    const selected = new Set(['/Users/you/Library/Caches/com.example.Zeta'])
    expect(uninstallTotals(detail, selected)).toEqual({bytes: 350, leftovers: 1})
    expect(uninstallTotals(detail, new Set())).toEqual({bytes: 300, leftovers: 0})
  })
  it('lists the selected leftover paths in display order and ignores unknown ones', () => {
    const selected = new Set(['/Users/you/Library/Preferences/com.example.Zeta.plist', '/elsewhere', '/Users/you/Library/Caches/com.example.Zeta'])
    expect(selectedLeftovers(detail, selected)).toEqual([
      '/Users/you/Library/Caches/com.example.Zeta', '/Users/you/Library/Preferences/com.example.Zeta.plist',
    ])
  })
  it('toggles one leftover without touching the others', () => {
    const s = toggleLeftover(new Set(['a', 'b']), 'a')
    expect([...s]).toEqual(['b'])
    expect([...toggleLeftover(s, 'a')].sort()).toEqual(['a', 'b'])
  })
})

describe('monogram chip', () => {
  it('uses the initials of the first two words', () => {
    expect(appMonogram('Visual Studio Code')).toBe('VS')
    expect(appMonogram('figma')).toBe('F')
    expect(appMonogram('  ')).toBe('?')
  })
  it('picks a stable color per bundle ID', () => {
    expect(appColor('com.example.Zeta')).toBe(appColor('com.example.Zeta'))
    expect(appColor('com.example.Zeta')).toMatch(/^#[0-9A-F]{6}$/i)
  })
})
