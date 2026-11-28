import {Button} from '../atoms/Button'
import {Icon} from '../atoms/Icon'

export function PermissionBanner({onOpenSettings}: { onOpenSettings: () => void }) {
  return (
    <div className="mx-6 mt-2 flex items-center gap-4 rounded-2xl gradient-border px-5 py-3.5">
      <div className="size-9 rounded-xl bg-blue/15 text-blue grid place-items-center shrink-0">
        <Icon name="shield" size={18}/>
      </div>
      <div className="flex-1 text-sm">
        <div className="font-medium">Grant Full Disk Access to scan absolutely everything</div>
        <div className="text-muted text-xs mt-0.5">
          macOS hides Mail, Messages, Safari and other app folders until you allow it.
          Turn on Desahogo in System Settings, then reopen the app.
        </div>
      </div>
      <Button size="sm" variant="secondary" onClick={onOpenSettings}>Open Settings</Button>
    </div>
  )
}
