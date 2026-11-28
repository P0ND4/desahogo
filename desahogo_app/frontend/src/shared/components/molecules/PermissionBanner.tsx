import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../atoms/Button'
import {Icon} from '../atoms/Icon'

export function PermissionBanner({onOpenSettings}: { onOpenSettings: () => void }) {
  const {t} = useI18n()
  return (
    <div className="ml-1 mr-6 mt-1 mb-2 flex items-center gap-4 rounded-2xl gradient-border px-5 py-3.5">
      <div className="size-9 rounded-xl bg-blue/15 text-blue grid place-items-center shrink-0">
        <Icon name="shield" size={18}/>
      </div>
      <div className="flex-1 text-sm">
        <div className="font-medium">{t('permission.title')}</div>
        <div className="text-muted text-xs mt-0.5">{t('permission.body')}</div>
      </div>
      <Button size="sm" variant="secondary" onClick={onOpenSettings}>{t('permission.openSettings')}</Button>
    </div>
  )
}
