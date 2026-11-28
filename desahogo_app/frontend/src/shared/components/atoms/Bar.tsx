interface BarProps {
  percent: number
  color?: string
  height?: number
}

/** Horizontal usage bar. Without a color it uses the brand gradient. */
export function Bar({percent, color, height = 6}: BarProps) {
  return (
    <div className="w-full rounded-full bg-white/5 overflow-hidden" style={{height}}>
      <div
        className={`h-full rounded-full transition-[width] duration-700 ease-out ${color ? '' : 'gradient-bg'}`}
        style={{width: `${Math.max(percent, percent > 0 ? 1.5 : 0)}%`, background: color}}
      />
    </div>
  )
}
