interface SwitchProps {
  checked: boolean
  disabled?: boolean
  label: string
  onChange: () => void
}

/** macOS-style toggle switch with the brand gradient when on. */
export function Switch({checked, disabled, label, onChange}: SwitchProps) {
  return (
    <button type="button" role="switch" aria-checked={checked} aria-label={label} disabled={disabled}
            onClick={onChange}
            className={`no-drag relative h-6 w-10 shrink-0 rounded-full transition-colors cursor-default
              disabled:opacity-40 ${checked ? 'gradient-bg' : 'bg-white/15'}`}>
      <span className={`absolute left-0.5 top-0.5 size-5 rounded-full bg-white shadow transition-transform
        ${checked ? 'translate-x-4' : 'translate-x-0'}`}/>
    </button>
  )
}
