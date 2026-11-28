import {Icon} from './Icon'

interface CheckboxProps {
  checked: boolean
  disabled?: boolean
  label: string
  onChange: () => void
}

/** Rounded checkbox with the brand gradient when checked. */
export function Checkbox({checked, disabled, label, onChange}: CheckboxProps) {
  return (
    <button type="button" role="checkbox" aria-checked={checked} aria-label={label} disabled={disabled}
            onClick={onChange}
            className={`no-drag size-[18px] shrink-0 rounded-md grid place-items-center transition-colors cursor-default
              disabled:opacity-40 ${checked ? 'gradient-bg text-white' : 'ring-1 ring-inset ring-white/25 hover:ring-white/40'}`}>
      {checked && <Icon name="check" size={12} strokeWidth={3}/>}
    </button>
  )
}
