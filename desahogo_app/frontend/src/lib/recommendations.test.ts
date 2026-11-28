import {describe, expect, it} from 'vitest'
import type {Recommendation} from './types'
import {
  TIME_MACHINE_ID, canApply, groupRecommendations, parseSnapshotDate, selectedBytes, toggleAll, togglePath,
} from './recommendations'

const rec = (over: Partial<Recommendation>): Recommendation => ({
  id: 'x', kind: 'command', bytes: 0, items: [], commands: [], permanent: false, needsAdmin: false,
  available: true, actionable: true, reason: '', detail: '', snapshots: [], purgeableBytes: 0, ...over,
})

describe('groupRecommendations', () => {
  it('splits actionable, Time Machine and unavailable, largest first', () => {
    const g = groupRecommendations([
      rec({id: 'small', bytes: 1}),
      rec({id: 'none', available: false, reason: 'not_installed'}),
      rec({id: TIME_MACHINE_ID, actionable: false, reason: 'no_snapshots', purgeableBytes: 5}),
      rec({id: 'big', bytes: 9}),
    ])
    expect(g.actionable.map(r => r.id)).toEqual(['big', 'small'])
    expect(g.timeMachine?.id).toBe(TIME_MACHINE_ID)
    expect(g.unavailable.map(r => r.id)).toEqual(['none'])
  })
  it('puts an unavailable Time Machine with the other unavailable ones', () => {
    const g = groupRecommendations([rec({id: TIME_MACHINE_ID, available: false, reason: 'nothing_to_clean'})])
    expect(g.timeMachine).toBeNull()
    expect(g.unavailable).toHaveLength(1)
  })
})

describe('selection', () => {
  const trash = rec({
    id: 'old_downloads', kind: 'trash', bytes: 30,
    items: [{path: '/a', name: 'a', bytes: 10, modifiedMs: 0}, {path: '/b', name: 'b', bytes: 20, modifiedMs: 0}],
  })
  it('adds up only selected items', () => {
    expect(selectedBytes(trash, new Set(['/b']))).toBe(20)
    expect(selectedBytes(trash, new Set(['/zzz']))).toBe(0)
  })
  it('uses the estimate for command recommendations', () => {
    expect(selectedBytes(rec({bytes: 7}), new Set())).toBe(7)
  })
  it('toggles one path and all paths without mutating', () => {
    const s = new Set(['/a'])
    expect([...togglePath(s, '/a')]).toEqual([])
    expect([...togglePath(s, '/b')].sort()).toEqual(['/a', '/b'])
    expect([...s]).toEqual(['/a'])
    expect([...toggleAll(trash, new Set(['/a']))].sort()).toEqual(['/a', '/b'])
    expect([...toggleAll(trash, new Set(['/a', '/b']))]).toEqual([])
  })
})

describe('canApply', () => {
  it('needs a selection for Trash recommendations', () => {
    const trash = rec({kind: 'trash', items: [{path: '/a', name: 'a', bytes: 1, modifiedMs: 0}]})
    expect(canApply(trash, new Set())).toBe(false)
    expect(canApply(trash, new Set(['/a']))).toBe(true)
  })
  it('refuses unavailable or informational recommendations', () => {
    expect(canApply(rec({available: false}), new Set())).toBe(false)
    expect(canApply(rec({actionable: false}), new Set())).toBe(false)
    expect(canApply(rec({}), new Set())).toBe(true)
  })
})

describe('parseSnapshotDate', () => {
  it('reads tmutil dates as local time', () => {
    const d = parseSnapshotDate('2026-11-20-101530')!
    expect([d.getFullYear(), d.getMonth(), d.getDate(), d.getHours(), d.getMinutes(), d.getSeconds()])
      .toEqual([2026, 10, 20, 10, 15, 30])
  })
  it('rejects anything else', () => {
    expect(parseSnapshotDate('2026-11-20')).toBeNull()
    expect(parseSnapshotDate('2026-11-20-101530; rm')).toBeNull()
  })
})
