import type {ReactNode} from 'react'

interface SettingRowProps {
  title: string
  hint?: string
  control: ReactNode
}

/** One preference: its title and hint on the left, the control on the right. */
export function SettingRow({title, hint, control}: SettingRowProps) {
  return (
    <div className="flex items-start gap-4 py-3">
      <div className="flex-1 min-w-0">
        <div className="text-sm font-medium">{title}</div>
        {hint && <p className="text-xs text-muted mt-0.5 leading-snug">{hint}</p>}
      </div>
      <div className="shrink-0 pt-0.5">{control}</div>
    </div>
  )
}
