// Pure helpers for the History section: periods, baselines, deltas and chart geometry. No React here.
import {formatBytes} from '../../../shared/lib/format'
import type {FreeSample, SnapshotSummary} from '../../../shared/lib/types'

const DAY_MS = 86_400_000

export const PERIODS = ['7d', '30d', '90d', 'all'] as const
export type Period = (typeof PERIODS)[number]

const PERIOD_DAYS: Record<Exclude<Period, 'all'>, number> = {'7d': 7, '30d': 30, '90d': 90}

export const COMPARE_MODES = ['previous', 'week', 'month', 'first'] as const
export type CompareMode = (typeof COMPARE_MODES)[number]

const time = (iso: string) => Date.parse(iso)

/** Samples inside the period ending at nowMs, oldest first. */
export function filterSamples(samples: readonly FreeSample[], period: Period, nowMs: number): FreeSample[] {
  const sorted = [...samples].sort((a, b) => time(a.at) - time(b.at))
  if (period === 'all') return sorted
  const from = nowMs - PERIOD_DAYS[period] * DAY_MS
  return sorted.filter(s => time(s.at) >= from)
}

/** Change of free space from the first to the last sample, with the days between them. */
export function freeChange(samples: readonly FreeSample[]): {delta: number, days: number} | null {
  if (samples.length < 2) return null
  const first = samples[0]
  const last = samples[samples.length - 1]
  return {delta: last.free - first.free, days: Math.round((time(last.at) - time(first.at)) / DAY_MS)}
}

/** Signed size: "+5 GB", "−12.4 GB" (true minus sign), "0 B". */
export function formatDelta(bytes: number, locale = 'en'): string {
  if (!bytes) return '0 B'
  return `${bytes > 0 ? '+' : '−'}${formatBytes(Math.abs(bytes), locale)}`
}

/** Width of a delta bar, 0–100, against the largest absolute change. */
export function deltaPercent(delta: number, maxAbs: number): number {
  if (maxAbs <= 0) return 0
  return Math.min(100, (Math.abs(delta) / maxAbs) * 100)
}

/** Snapshot to compare the latest one with, or null with fewer than two snapshots. */
export function baselineFor(snapshots: readonly SnapshotSummary[], mode: CompareMode): string | null {
  if (snapshots.length < 2) return null
  const sorted = [...snapshots].sort((a, b) => time(a.takenAt) - time(b.takenAt))
  const latest = sorted[sorted.length - 1]
  const earlier = sorted.slice(0, -1)
  if (mode === 'first') return earlier[0].id
  if (mode === 'previous') return earlier[earlier.length - 1].id
  const minAge = (mode === 'week' ? 7 : 30) * DAY_MS
  for (let i = earlier.length - 1; i >= 0; i--) {
    if (time(latest.takenAt) - time(earlier[i].takenAt) >= minAge) return earlier[i].id
  }
  return earlier[0].id
}

/** Round tick values covering [min, max] in about `count` steps. */
export function niceTicks(min: number, max: number, count: number): number[] {
  if (!(max > min)) {
    const pad = Math.abs(min) * 0.1 || 1
    return niceTicks(min - pad, max + pad, count)
  }
  const raw = (max - min) / Math.max(1, count)
  const mag = 10 ** Math.floor(Math.log10(raw))
  const norm = raw / mag
  const step = (norm <= 1 ? 1 : norm <= 2 ? 2 : norm <= 2.5 ? 2.5 : norm <= 5 ? 5 : 10) * mag
  const start = Math.floor(min / step) * step
  const end = Math.ceil(max / step) * step
  const ticks: number[] = []
  for (let i = 0; start + i * step <= end + step / 1e6; i++) ticks.push(parseFloat((start + i * step).toPrecision(12)))
  return ticks
}

export interface ChartBox {
  width: number
  height: number
  padLeft: number
  padRight: number
  padTop: number
  padBottom: number
}

export interface ChartPoint {
  x: number
  y: number
  sample: FreeSample
}

export interface ChartGeometry {
  points: ChartPoint[]
  line: string
  area: string
  yTicks: number[]
  /** Maps a free space value to its y coordinate. */
  y: (value: number) => number
  /** Bottom of the plot area. */
  baseline: number
}

const round = (n: number) => Math.round(n * 10) / 10

/** Scales samples (oldest first) into an SVG box: time on x, free space on y. */
export function chartGeometry(samples: readonly FreeSample[], box: ChartBox): ChartGeometry {
  const left = box.padLeft
  const right = box.width - box.padRight
  const top = box.padTop
  const bottom = box.height - box.padBottom
  if (samples.length === 0) return {points: [], line: '', area: '', yTicks: [], y: () => bottom, baseline: bottom}
  const values = samples.map(s => s.free)
  const yTicks = niceTicks(Math.min(...values), Math.max(...values), 4)
  const lo = yTicks[0]
  const hi = yTicks[yTicks.length - 1]
  const t0 = time(samples[0].at)
  const t1 = time(samples[samples.length - 1].at)
  const x = (t: number) => (t1 > t0 ? left + ((t - t0) / (t1 - t0)) * (right - left) : (left + right) / 2)
  const y = (v: number) => bottom - ((v - lo) / (hi - lo)) * (bottom - top)
  const points = samples.map(s => ({x: round(x(time(s.at))), y: round(y(s.free)), sample: s}))
  const line = points.map((p, i) => `${i ? 'L' : 'M'}${p.x},${p.y}`).join('')
  const area = `${line}L${points[points.length - 1].x},${bottom}L${points[0].x},${bottom}Z`
  return {points, line, area, yTicks, y, baseline: bottom}
}

/** Index of the point closest to x, or -1 when there are none. Points are sorted by x. */
export function nearestPoint(points: readonly {x: number}[], x: number): number {
  if (points.length === 0) return -1
  let lo = 0
  let hi = points.length - 1
  while (hi - lo > 1) {
    const mid = (lo + hi) >> 1
    if (points[mid].x <= x) lo = mid
    else hi = mid
  }
  return Math.abs(points[hi].x - x) < Math.abs(points[lo].x - x) ? hi : lo
}
