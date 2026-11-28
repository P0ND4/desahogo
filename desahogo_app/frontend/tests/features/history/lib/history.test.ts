import {describe, expect, it} from 'vitest'
import {
  baselineFor, chartGeometry, deltaPercent, filterSamples, formatDelta, freeChange, nearestPoint, niceTicks,
} from '../../../../src/features/history/lib/history'
import type {FreeSample, SnapshotSummary} from '../../../../src/shared/lib/types'

const DAY = 86_400_000
const NOW = Date.UTC(2026, 10, 28, 12)
const iso = (ms: number) => new Date(ms).toISOString()
const sample = (daysAgo: number, free: number): FreeSample => ({at: iso(NOW - daysAgo * DAY), free, total: 1000})
const snap = (id: string, daysAgo: number): SnapshotSummary => ({
  id, takenAt: iso(NOW - daysAgo * DAY), diskTotal: 1000, diskFree: 1, scannedBytes: 1, scannedFiles: 1,
})

describe('filterSamples', () => {
  const samples = [sample(100, 1), sample(40, 2), sample(20, 3), sample(6, 4), sample(0, 5)]
  it('keeps the samples inside the period, ending at now', () => {
    expect(filterSamples(samples, '7d', NOW).map(s => s.free)).toEqual([4, 5])
    expect(filterSamples(samples, '30d', NOW).map(s => s.free)).toEqual([3, 4, 5])
    expect(filterSamples(samples, '90d', NOW).map(s => s.free)).toEqual([2, 3, 4, 5])
  })
  it('keeps everything for "all" and sorts by time', () => {
    expect(filterSamples([sample(1, 9), sample(3, 8)], 'all', NOW).map(s => s.free)).toEqual([8, 9])
  })
})

describe('freeChange', () => {
  it('compares the first and last sample', () => {
    expect(freeChange([sample(7, 30e9), sample(3, 25e9), sample(0, 17.6e9)])).toEqual({delta: -12.4e9, days: 7})
  })
  it('is null with fewer than two samples', () => {
    expect(freeChange([sample(0, 1)])).toBeNull()
    expect(freeChange([])).toBeNull()
  })
})

describe('formatDelta', () => {
  it('signs growth and decrease with the locale decimal separator', () => {
    expect(formatDelta(5e9, 'en')).toBe('+5 GB')
    expect(formatDelta(-12.4e9, 'en')).toBe('−12.4 GB')
    expect(formatDelta(-12.4e9, 'es')).toBe('−12,4 GB')
    expect(formatDelta(0, 'en')).toBe('0 B')
  })
})

describe('deltaPercent', () => {
  it('sizes a delta bar against the largest change', () => {
    expect(deltaPercent(-5, 10)).toBe(50)
    expect(deltaPercent(20, 10)).toBe(100)
    expect(deltaPercent(3, 0)).toBe(0)
  })
})

describe('baselineFor', () => {
  const snaps = [snap('a', 40), snap('b', 9), snap('c', 5), snap('d', 1), snap('e', 0)]
  it('picks the snapshot each compare mode asks for', () => {
    expect(baselineFor(snaps, 'previous')).toBe('d')
    expect(baselineFor(snaps, 'week')).toBe('b')
    expect(baselineFor(snaps, 'month')).toBe('a')
    expect(baselineFor(snaps, 'first')).toBe('a')
  })
  it('falls back to the oldest when nothing is old enough', () => {
    expect(baselineFor([snap('x', 3), snap('y', 0)], 'month')).toBe('x')
  })
  it('is null with fewer than two snapshots', () => {
    expect(baselineFor([snap('x', 0)], 'week')).toBeNull()
    expect(baselineFor([], 'first')).toBeNull()
  })
})

describe('niceTicks', () => {
  it('returns round steps covering the range', () => {
    expect(niceTicks(17e9, 54e9, 4)).toEqual([10e9, 20e9, 30e9, 40e9, 50e9, 60e9])
    expect(niceTicks(0, 1, 5)).toEqual([0, 0.2, 0.4, 0.6, 0.8, 1])
  })
  it('handles a flat series', () => {
    const ticks = niceTicks(5e9, 5e9, 4)
    expect(ticks.length).toBeGreaterThanOrEqual(2)
    expect(ticks[0]).toBeLessThanOrEqual(5e9)
    expect(ticks[ticks.length - 1]).toBeGreaterThanOrEqual(5e9)
  })
})

describe('chartGeometry', () => {
  const samples = [sample(2, 20e9), sample(1, 40e9), sample(0, 30e9)]
  const g = chartGeometry(samples, {width: 200, height: 100, padLeft: 0, padRight: 0, padTop: 0, padBottom: 0})
  it('maps time to x and free space to y inside the plot', () => {
    expect(g.points.map(p => p.x)).toEqual([0, 100, 200])
    const [lo, hi] = [g.yTicks[0], g.yTicks[g.yTicks.length - 1]]
    expect(lo).toBeLessThanOrEqual(20e9)
    expect(hi).toBeGreaterThanOrEqual(40e9)
    expect(g.points[1].y).toBeLessThan(g.points[2].y)
    expect(g.points[2].y).toBeLessThan(g.points[0].y)
    for (const p of g.points) {
      expect(p.y).toBeGreaterThanOrEqual(0)
      expect(p.y).toBeLessThanOrEqual(100)
    }
  })
  it('builds a line and a closed area path', () => {
    expect(g.line.startsWith('M0,')).toBe(true)
    expect(g.line.split('L')).toHaveLength(3)
    expect(g.area.endsWith('Z')).toBe(true)
  })
  it('is empty without samples', () => {
    const e = chartGeometry([], {width: 100, height: 50, padLeft: 0, padRight: 0, padTop: 0, padBottom: 0})
    expect(e.points).toEqual([])
    expect(e.line).toBe('')
  })
})

describe('nearestPoint', () => {
  it('finds the point closest to the pointer x', () => {
    const pts = [{x: 0}, {x: 10}, {x: 30}]
    expect(nearestPoint(pts, 4)).toBe(0)
    expect(nearestPoint(pts, 6)).toBe(1)
    expect(nearestPoint(pts, 100)).toBe(2)
    expect(nearestPoint([], 3)).toBe(-1)
  })
})
