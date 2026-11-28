import {Icon, type IconName} from '../atoms/Icon'

interface StatProps {
  icon: IconName
  label: string
  value: string
  hint?: string
}

export function Stat({icon, label, value, hint}: StatProps) {
  return (
    <div className="flex items-center gap-3 min-w-0" title={hint}>
      <span className="size-8 rounded-xl bg-white/[0.05] grid place-items-center text-muted shrink-0">
        <Icon name={icon} size={15}/>
      </span>
      <div className="min-w-0">
        <div className="text-[11px] text-muted truncate">{label}</div>
        <div className="text-sm font-medium tabular-nums whitespace-nowrap truncate">{value}</div>
      </div>
    </div>
  )
}
