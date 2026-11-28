import {describe, expect, it} from 'vitest'
import {squarify, type Rect} from '../../../../src/features/space-map/lib/treemap'

const bounds: Rect = {x: 10, y: 20, w: 600, h: 400}
const EPS = 1e-6

const overlaps = (a: Rect, b: Rect) =>
  a.x + a.w > b.x + EPS && b.x + b.w > a.x + EPS && a.y + a.h > b.y + EPS && b.y + b.h > a.y + EPS

describe('squarify', () => {
  const values = [500, 300, 300, 120, 80, 40, 25, 10, 3, 1]
  const tiles = squarify(values, v => v, bounds)
  const total = values.reduce((s, v) => s + v, 0)

  it('returns one tile per positive value, largest first, keeping the original index', () => {
    expect(tiles).toHaveLength(values.length)
    expect(tiles.map(t => t.value)).toEqual([...values].sort((a, b) => b - a))
    tiles.forEach(t => expect(values[t.index]).toBe(t.value))
  })

  it('gives every tile an area proportional to its value', () => {
    const area = bounds.w * bounds.h
    for (const t of tiles) expect(t.w * t.h).toBeCloseTo((t.value / total) * area, 4)
  })

  it('keeps every tile inside the bounds', () => {
    for (const t of tiles) {
      expect(t.x).toBeGreaterThanOrEqual(bounds.x - EPS)
      expect(t.y).toBeGreaterThanOrEqual(bounds.y - EPS)
      expect(t.x + t.w).toBeLessThanOrEqual(bounds.x + bounds.w + EPS)
      expect(t.y + t.h).toBeLessThanOrEqual(bounds.y + bounds.h + EPS)
    }
  })

  it('never overlaps two tiles and covers the whole area', () => {
    for (let i = 0; i < tiles.length; i++)
      for (let j = i + 1; j < tiles.length; j++) expect(overlaps(tiles[i], tiles[j])).toBe(false)
    expect(tiles.reduce((s, t) => s + t.w * t.h, 0)).toBeCloseTo(bounds.w * bounds.h, 4)
  })

  it('keeps tiles close to square', () => {
    const worst = Math.max(...tiles.slice(0, 4).map(t => Math.max(t.w / t.h, t.h / t.w)))
    expect(worst).toBeLessThan(3)
  })

  it('skips zero, negative and non-finite values and handles tiny ones', () => {
    const t = squarify([0, 1e12, -5, Number.NaN, 1, 0], v => v, bounds)
    expect(t.map(x => x.index)).toEqual([1, 4])
    expect(t[1].w * t[1].h).toBeGreaterThan(0)
    t.forEach(x => [x.x, x.y, x.w, x.h].forEach(n => expect(Number.isFinite(n)).toBe(true)))
  })

  it('returns nothing for empty input or empty bounds', () => {
    expect(squarify([], v => v, bounds)).toEqual([])
    expect(squarify([0, 0], v => v, bounds)).toEqual([])
    expect(squarify([1, 2], v => v, {x: 0, y: 0, w: 0, h: 100})).toEqual([])
  })

  it('fills the bounds with a single item', () => {
    const [t] = squarify([{size: 7}], i => i.size, bounds)
    expect(t).toMatchObject({...bounds, value: 7, index: 0})
  })
})
