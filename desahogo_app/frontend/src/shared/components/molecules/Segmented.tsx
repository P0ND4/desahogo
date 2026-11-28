interface SegmentedProps<T extends string> {
  label: string
  options: readonly {value: T, label: string}[]
  value: T
  onChange: (value: T) => void
}

/** A compact single choice between a few options, shown as a pill group. */
export function Segmented<T extends string>({label, options, value, onChange}: SegmentedProps<T>) {
  return (
    <div role="radiogroup" aria-label={label} className="no-drag inline-flex items-center gap-0.5 p-0.5 rounded-full bg-white/[0.04] ring-1 ring-white/[0.06]">
      {options.map(o => {
        const selected = o.value === value
        return (
          <button key={o.value} role="radio" aria-checked={selected} onClick={() => onChange(o.value)}
                  className={`h-7 px-3 rounded-full text-xs whitespace-nowrap transition-colors cursor-default
                    ${selected ? 'bg-white/[0.1] text-text' : 'text-muted hover:text-text'}`}>
            {o.label}
          </button>
        )
      })}
    </div>
  )
}
