import {useId, useMemo, useState, type PointerEvent} from 'react'
import {chartGeometry, nearestPoint} from '../lib/history'
import {formatBytes} from '../../../shared/lib/format'
import type {FreeSample} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useElementSize} from '../../../shared/hooks/useElementSize'

interface FreeSpaceChartProps {
  /** Samples to draw, oldest first. */
  samples: readonly FreeSample[]
  height?: number
}

const PAD = {padLeft: 56, padRight: 12, padTop: 12, padBottom: 26}

/** Area chart of free disk space over time with a hover tooltip. Pure SVG. */
export function FreeSpaceChart({samples, height = 220}: FreeSpaceChartProps) {
  const {t, locale} = useI18n()
  const {ref, width} = useElementSize<HTMLDivElement>()
  const [hover, setHover] = useState<number | null>(null)
  const gradientId = useId()
  const g = useMemo(() => chartGeometry(samples, {width: Math.max(width, 1), height, ...PAD}), [samples, width, height])

  const xTicks = useMemo(() => {
    if (g.points.length < 2) return []
    const spanDays = (Date.parse(samples[samples.length - 1].at) - Date.parse(samples[0].at)) / 86_400_000
    const fmt = new Intl.DateTimeFormat(locale, spanDays <= 2 ? {hour: 'numeric', minute: '2-digit'} : {day: 'numeric', month: 'short'})
    const count = Math.max(2, Math.min(6, Math.floor(width / 120)))
    return Array.from({length: count}, (_, i) => {
      const p = g.points[Math.round((i / (count - 1)) * (g.points.length - 1))]
      return {x: p.x, label: fmt.format(Date.parse(p.sample.at)), anchor: (i === 0 ? 'start' : i === count - 1 ? 'end' : 'middle') as 'start' | 'end' | 'middle'}
    })
  }, [g, samples, locale, width])

  const onMove = (e: PointerEvent<SVGSVGElement>) => {
    const box = e.currentTarget.getBoundingClientRect()
    const i = nearestPoint(g.points, e.clientX - box.left)
    setHover(i < 0 ? null : i)
  }

  const point = hover !== null ? g.points[hover] : null
  const tipDate = point
    ? new Intl.DateTimeFormat(locale, {day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit'}).format(Date.parse(point.sample.at))
    : ''
  const plotRight = width - PAD.padRight

  return (
    <div ref={ref} className="relative w-full" style={{height}}>
      {width > 0 && g.points.length > 0 && (
        <svg width={width} height={height} role="img" aria-label={t('history.chartLabel')}
             onPointerMove={onMove} onPointerLeave={() => setHover(null)} className="block overflow-visible">
          <defs>
            <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#9b72cb" stopOpacity="0.38"/>
              <stop offset="100%" stopColor="#4285f4" stopOpacity="0"/>
            </linearGradient>
          </defs>
          {g.yTicks.map(v => (
            <g key={v}>
              <line x1={PAD.padLeft} x2={plotRight} y1={g.y(v)} y2={g.y(v)} stroke="rgba(255,255,255,0.06)"/>
              <text x={PAD.padLeft - 10} y={g.y(v)} dy="0.32em" textAnchor="end" className="fill-muted text-[10px] tabular-nums">
                {formatBytes(v, locale)}
              </text>
            </g>
          ))}
          {xTicks.map(tk => (
            <text key={`${tk.x}-${tk.label}`} x={tk.x} y={height - 6} textAnchor={tk.anchor} className="fill-muted text-[10px]">
              {tk.label}
            </text>
          ))}
          <path d={g.area} fill={`url(#${gradientId})`}/>
          <path d={g.line} fill="none" stroke="#9b72cb" strokeWidth={2} strokeLinejoin="round" strokeLinecap="round"/>
          {point && (
            <g pointerEvents="none">
              <line x1={point.x} x2={point.x} y1={PAD.padTop} y2={g.baseline} stroke="rgba(255,255,255,0.25)" strokeDasharray="3 3"/>
              <circle cx={point.x} cy={point.y} r={4.5} fill="#131314" stroke="#d96570" strokeWidth={2}/>
            </g>
          )}
          {/* Transparent hit area so the whole plot reacts to the pointer. */}
          <rect x={PAD.padLeft} y={PAD.padTop} width={Math.max(0, plotRight - PAD.padLeft)} height={Math.max(0, g.baseline - PAD.padTop)}
                fill="transparent"/>
        </svg>
      )}
      {point && (
        <div className="pointer-events-none absolute z-10 rounded-xl bg-surface-2/95 ring-1 ring-white/10 px-3 py-2 shadow-lg text-xs whitespace-nowrap"
             style={{
               left: Math.min(Math.max(point.x, 80), width - 80), top: Math.max(0, point.y - 58),
               transform: 'translateX(-50%)',
             }}>
          <div className="text-muted">{tipDate}</div>
          <div className="font-medium tabular-nums">{t('history.tooltipFree', {size: formatBytes(point.sample.free, locale)})}</div>
        </div>
      )}
    </div>
  )
}
