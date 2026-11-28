import {Icon} from '../atoms/Icon'

interface LanguageSelectProps {
  value: string
  label: string
  options: { code: string; name: string }[]
  onChange: (code: string) => void
}

export function LanguageSelect({value, label, options, onChange}: LanguageSelectProps) {
  return (
    <label className="no-drag relative flex items-center gap-1.5 h-8 pl-2.5 pr-7 rounded-full text-xs text-muted
                      hover:text-text hover:bg-surface-2 transition-colors" title={label}>
      <Icon name="globe" size={14}/>
      <select aria-label={label} value={value} onChange={e => onChange(e.target.value)}
              className="appearance-none bg-transparent outline-none cursor-default pr-1">
        {options.map(o => <option key={o.code} value={o.code}>{o.name}</option>)}
      </select>
      <Icon name="chevronDown" size={12} className="absolute right-2.5 pointer-events-none"/>
    </label>
  )
}
