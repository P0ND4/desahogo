import type {CSSProperties} from 'react'
import {sliderPercent, THRESHOLD_MAX, THRESHOLD_MIN} from '../../../shared/lib/settings'

interface SliderProps {
  value: number
  label: string
  disabled?: boolean
  onChange: (value: number) => void
}

/** Range input for the alert threshold, filled with the brand gradient up to the thumb. */
export function Slider({value, label, disabled, onChange}: SliderProps) {
  const pct = sliderPercent(value)
  return (
    <input type="range" min={THRESHOLD_MIN} max={THRESHOLD_MAX} step={1} value={value} aria-label={label}
           disabled={disabled} onChange={e => onChange(Number(e.target.value))}
           className="no-drag slider w-full cursor-default disabled:opacity-40"
           style={{'--fill': `${pct}%`} as CSSProperties}/>
  )
}
