export function Stat({label, value}: { label: string; value: string }) {
  return (
    <div className="flex-1 rounded-2xl bg-surface-2/60 px-3 py-2.5">
      <div className="text-[11px] uppercase tracking-wider text-muted">{label}</div>
      <div className="text-sm font-medium tabular-nums mt-0.5">{value}</div>
    </div>
  )
}
