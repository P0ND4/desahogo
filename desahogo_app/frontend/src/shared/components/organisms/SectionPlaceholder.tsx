import type {ReactNode} from 'react'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon, type IconName} from '../atoms/Icon'

interface SectionPlaceholderProps {
  icon: IconName
  title: string
  description: string
  /** Optional hint shown under the description (e.g. "run a scan first"). */
  notice?: string
  action?: ReactNode
  /** Shows the "Coming soon" badge. Defaults to true. */
  comingSoon?: boolean
}

/** Placeholder for a section that is not built yet. */
export function SectionPlaceholder({icon, title, description, notice, action, comingSoon = true}: SectionPlaceholderProps) {
  const {t} = useI18n()
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-6 px-8 pb-16 text-center">
      <div className="relative">
        <div className="absolute inset-0 -m-6 rounded-full bg-[radial-gradient(closest-side,rgba(155,114,203,0.22),transparent)]"/>
        <span className="relative size-20 rounded-3xl gradient-border grid place-items-center glow">
          <Icon name={icon} size={34} className="text-purple"/>
        </span>
      </div>
      <div className="max-w-md">
        {comingSoon && (
          <span className="inline-block text-[10px] uppercase tracking-wider text-purple bg-purple/10 px-2 py-0.5 rounded-md">
            {t('placeholder.comingSoon')}
          </span>
        )}
        <h1 className="mt-3 text-3xl font-semibold tracking-tight">{title}</h1>
        <p className="text-muted mt-3 text-sm leading-relaxed">{description}</p>
        {notice && (
          <p className="mt-5 inline-flex items-center gap-2 text-sm text-text bg-white/[0.05] ring-1 ring-white/10 rounded-xl px-3 py-2">
            <Icon name="search" size={15} className="text-blue"/>{notice}
          </p>
        )}
      </div>
      {action}
    </div>
  )
}
