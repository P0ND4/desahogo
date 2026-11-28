import {describe, expect, it} from 'vitest'
import type {Recommendation, RecommendationResult} from '../../../src/shared/lib/types'
import {
  TIME_MACHINE_ID, canApply, groupItems, groupRecommendations, initialSelection, isSelectable, parseSnapshotDate,
  selectedBytes, selectedCommands, toggleAll, togglePath, afterApply, mergeSelection} from '../../../src/shared/lib/recommendations'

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

describe('item commands and default selection', () => {
  const runtimes = rec({
    id: 'simulator_runtimes', kind: 'command', selectable: true, bytes: 30, permanent: true,
    commands: ['xcrun simctl runtime delete A', 'xcrun simctl runtime delete B'],
    items: [
      {path: 'A', name: 'iOS 26', bytes: 20, modifiedMs: 0, command: 'xcrun simctl runtime delete A', deselected: true},
      {path: 'B', name: 'iOS 17', bytes: 10, modifiedMs: 0, command: 'xcrun simctl runtime delete B'},
    ],
  })
  it('treats selectable command recommendations like Trash ones for selection', () => {
    expect(isSelectable(runtimes)).toBe(true)
    expect(isSelectable(rec({kind: 'trash'}))).toBe(true)
    expect(isSelectable(rec({kind: 'command'}))).toBe(false)
    expect(selectedBytes(runtimes, new Set(['B']))).toBe(10)
    expect(canApply(runtimes, new Set())).toBe(false)
    expect(canApply(runtimes, new Set(['B']))).toBe(true)
  })
  it('starts with every item selected except the deselected ones', () => {
    expect([...initialSelection(runtimes)]).toEqual(['B'])
  })
  it('lists only the commands of the selected items', () => {
    expect(selectedCommands(runtimes, new Set(['B']))).toEqual(['xcrun simctl runtime delete B'])
    expect(selectedCommands(runtimes, new Set())).toEqual([])
    const fixed = rec({commands: ['conda clean --all --yes']})
    expect(selectedCommands(fixed, new Set())).toEqual(['conda clean --all --yes'])
  })
})

describe('groupItems', () => {
  const item = (path: string, group?: string) => ({path, name: path, bytes: 1, modifiedMs: 0, group})
  it('keeps the first-seen order of groups and items', () => {
    const g = groupItems([item('/p/a/node_modules', '/p/a'), item('/p/b/target', '/p/b'), item('/p/a/dist', '/p/a')])
    expect(g.map(x => x.group)).toEqual(['/p/a', '/p/b'])
    expect(g[0].items.map(i => i.path)).toEqual(['/p/a/node_modules', '/p/a/dist'])
    expect(g[0].bytes).toBe(2)
  })
  it('puts ungrouped items in one unnamed group', () => {
    expect(groupItems([item('/x'), item('/y')])).toEqual([{group: '', bytes: 2, items: [item('/x'), item('/y')]}])
  })
})

describe('afterApply', () => {
  const item = (path: string, bytes: number) => ({path, name: path, bytes, modifiedMs: 0})
  const rec = (id: string, over: Partial<Recommendation> = {}): Recommendation => ({
    id, kind: 'trash', bytes: 0, items: [], commands: [], selectable: true,
    permanent: false, needsAdmin: false, available: true, actionable: true, reason: '', detail: '', snapshots: [], purgeableBytes: 0, ...over,
  })
  const result = (failures: {path: string; reason: string}[] = []): RecommendationResult =>
    ({freedBytes: 0, items: 0, failures, ran: [], usedAdmin: false})

  it('removes the moved items and updates the sizes without a new analysis', () => {
    const downloads = rec('old_downloads', {bytes: 600, items: [item('/a', 100), item('/b', 200), item('/c', 300)]})
    const docker = rec('docker_prune', {kind: 'command', bytes: 1000, selectable: false, commands: ['docker system prune -f']})
    const report = {recommendations: [downloads, docker], totalBytes: 1600, analyzedAtMs: 1}
    const next = afterApply(report, downloads, ['/a', '/b'], result([{path: '/b', reason: 'in use'}]))
    const d = next.recommendations.find(r => r.id === 'old_downloads')!
    expect(d.items.map(i => i.path)).toEqual(['/b', '/c'])
    expect(d.bytes).toBe(500)
    expect(next.totalBytes).toBe(1500)
    expect(next.recommendations.find(r => r.id === 'docker_prune')).toBe(docker)
  })

  it('drops a recommendation once nothing is left in it', () => {
    const r = rec('pip', {bytes: 50, items: [item('/p', 50)]})
    const next = afterApply({recommendations: [r], totalBytes: 50, analyzedAtMs: 1}, r, ['/p'], result())
    expect(next.recommendations).toEqual([])
    expect(next.totalBytes).toBe(0)
  })

  it('drops a command recommendation that ran without failures and keeps it when it failed', () => {
    const docker = rec('docker_prune', {kind: 'command', bytes: 1000, selectable: false})
    const report = {recommendations: [docker], totalBytes: 1000, analyzedAtMs: 1}
    expect(afterApply(report, docker, [], result()).recommendations).toEqual([])
    expect(afterApply(report, docker, [], result([{path: 'docker', reason: 'not running'}])).recommendations).toEqual([docker])
  })
})

describe('mergeSelection', () => {
  const item = (path: string) => ({path, name: path, bytes: 1, modifiedMs: 0})
  const rec = (id: string, items: ReturnType<typeof item>[]): Recommendation => ({
    id, kind: 'trash', bytes: items.length, items, commands: [], selectable: true,
    permanent: false, needsAdmin: false, available: true, actionable: true, reason: '', detail: '', snapshots: [], purgeableBytes: 0,
  })

  it('keeps what the user deselected for items that are still there and defaults new ones', () => {
    const before = {a: new Set(['/x'])} // the user unticked /y
    const fresh = [rec('a', [item('/x'), item('/y'), item('/z')]), rec('b', [item('/k')])]
    const merged = mergeSelection(before, [rec('a', [item('/x'), item('/y')])], fresh)
    expect([...merged.a].sort()).toEqual(['/x', '/z'])
    expect([...merged.b]).toEqual(['/k'])
  })
})
