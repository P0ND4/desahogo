import {Logo} from '../atoms/Logo'
import {Button} from '../atoms/Button'

interface TopBarProps {
  canRescan: boolean
  scanning: boolean
  onRescan: () => void
  onQuickClean: () => void
}

export function TopBar({canRescan, scanning, onRescan, onQuickClean}: TopBarProps) {
  return (
    <header className="drag h-16 shrink-0 flex items-center gap-3 pl-24 pr-5">
      <Logo size={26}/>
      <span className="text-lg font-semibold tracking-tight gradient-text">Desahogo</span>
      <div className="flex-1"/>
      {canRescan && (
        <Button variant="ghost" size="sm" icon="refresh" onClick={onRescan} disabled={scanning}>Rescan</Button>
      )}
      <Button variant="primary" icon="broom" onClick={onQuickClean} disabled={scanning}>Quick clean</Button>
    </header>
  )
}
