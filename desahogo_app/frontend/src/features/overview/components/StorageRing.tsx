import type {ReactNode} from 'react'

export interface RingSegment {
  key: string
  color: string
  bytes: number
}

interface StorageRingProps {
  segments: RingSegment[]
  total: number
  size?: number
  spinning?: boolean
  children?: ReactNode
}

const STROKE = 18
const GAP = 0.004 // fraction of the circle left between segments

/** Donut chart of disk usage. Segments are fractions of `total`. */
export function StorageRing({segments, total, size = 260, spinning = false, children}: StorageRingProps) {
  const r = (size - STROKE) / 2
  const c = 2 * Math.PI * r
  let offset = 0

  return (
    <div className="relative" style={{width: size, height: size}}>
      <svg width={size} height={size} className={spinning ? 'animate-spin-slow' : ''}>
        <defs>
          <linearGradient id="ring-g" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#4285F4"/>
            <stop offset="0.55" stopColor="#9B72CB"/>
            <stop offset="1" stopColor="#D96570"/>
          </linearGradient>
        </defs>
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="rgb(255 255 255 / 0.06)" strokeWidth={STROKE}/>
        {spinning ? (
          <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="url(#ring-g)" strokeWidth={STROKE}
                  strokeLinecap="round" strokeDasharray={`${c * 0.28} ${c}`}/>
        ) : (
          <g transform={`rotate(-90 ${size / 2} ${size / 2})`}>
            {total > 0 && segments.filter(s => s.bytes > 0).map(s => {
              const frac = s.bytes / total
              const len = Math.max(0, frac - GAP) * c
              const el = (
                <circle key={s.key} cx={size / 2} cy={size / 2} r={r} fill="none" stroke={s.color}
                        strokeWidth={STROKE} strokeDasharray={`${len} ${c}`} strokeDashoffset={-offset * c}
                        className="transition-all duration-700"/>
              )
              offset += frac
              return el
            })}
          </g>
        )}
      </svg>
      <div className="absolute inset-0 grid place-items-center text-center">{children}</div>
    </div>
  )
}
