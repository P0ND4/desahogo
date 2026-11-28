import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Logo} from '../../../shared/components/atoms/Logo'

interface AlertPreviewProps {
  title: string
  body: string
  dimmed?: boolean
}

/** Mock of the macOS notification the low-space alert shows. */
export function AlertPreview({title, body, dimmed}: AlertPreviewProps) {
  const {t} = useI18n()
  return (
    <div className={`rounded-2xl bg-white/[0.07] ring-1 ring-white/10 shadow-lg px-3.5 py-3 flex gap-3 transition-opacity
                     ${dimmed ? 'opacity-40' : ''}`}>
      <Logo size={34}/>
      <div className="flex-1 min-w-0">
        <div className="flex items-baseline gap-2">
          <span className="text-[13px] font-semibold truncate">{title}</span>
          <span className="flex-1"/>
          <span className="text-[11px] text-muted shrink-0">{t('settings.now')}</span>
        </div>
        <p className="text-[13px] text-text/85 leading-snug mt-0.5">{body}</p>
      </div>
    </div>
  )
}
