// Pure squarified treemap layout (Bruls, Huizing & van Wijk). No React here.

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

export interface TreemapTile<T> extends Rect {
  item: T
  value: number
  /** Position of the item in the input array. */
  index: number
}

interface Entry<T> {
  item: T
  value: number
  index: number
  area: number
}

/** Worst aspect ratio of a row laid along a side of the given length. */
function worst(sum: number, max: number, min: number, side: number): number {
  const s2 = sum * sum
  const side2 = side * side
  return Math.max((side2 * max) / s2, s2 / (side2 * min))
}

/**
 * Lays items out as rectangles whose areas are proportional to their values,
 * largest first, keeping tiles as square as possible. Items whose value is not
 * a positive finite number get no tile.
 */
export function squarify<T>(items: readonly T[], value: (item: T) => number, bounds: Rect): TreemapTile<T>[] {
  if (!(bounds.w > 0 && bounds.h > 0)) return []
  const entries: Entry<T>[] = []
  items.forEach((item, index) => {
    const v = value(item)
    if (Number.isFinite(v) && v > 0) entries.push({item, value: v, index, area: 0})
  })
  const total = entries.reduce((s, e) => s + e.value, 0)
  if (entries.length === 0 || !(total > 0)) return []
  entries.sort((a, b) => b.value - a.value || a.index - b.index)
  const scale = (bounds.w * bounds.h) / total
  entries.forEach(e => (e.area = e.value * scale))

  const out: TreemapTile<T>[] = []
  const free = {...bounds}

  const layoutRow = (row: Entry<T>[], sum: number, last: boolean) => {
    if (free.w >= free.h) {
      // A column on the left side.
      const width = last ? free.w : Math.min(free.w, sum / free.h)
      let y = free.y
      row.forEach((e, i) => {
        const h = i === row.length - 1 ? free.y + free.h - y : e.area / width
        out.push({item: e.item, value: e.value, index: e.index, x: free.x, y, w: width, h: Math.max(0, h)})
        y += h
      })
      free.x += width
      free.w = Math.max(0, free.w - width)
    } else {
      // A row along the top side.
      const height = last ? free.h : Math.min(free.h, sum / free.w)
      let x = free.x
      row.forEach((e, i) => {
        const w = i === row.length - 1 ? free.x + free.w - x : e.area / height
        out.push({item: e.item, value: e.value, index: e.index, x, y: free.y, w: Math.max(0, w), h: height})
        x += w
      })
      free.y += height
      free.h = Math.max(0, free.h - height)
    }
  }

  let row: Entry<T>[] = []
  let sum = 0
  let max = 0
  let min = Infinity
  for (let i = 0; i < entries.length; i++) {
    const e = entries[i]
    const side = Math.min(free.w, free.h)
    if (row.length === 0 || worst(sum + e.area, Math.max(max, e.area), Math.min(min, e.area), side) <= worst(sum, max, min, side)) {
      row.push(e)
      sum += e.area
      max = Math.max(max, e.area)
      min = Math.min(min, e.area)
      continue
    }
    layoutRow(row, sum, false)
    row = [e]
    sum = e.area
    max = e.area
    min = e.area
  }
  layoutRow(row, sum, true)
  return out
}
