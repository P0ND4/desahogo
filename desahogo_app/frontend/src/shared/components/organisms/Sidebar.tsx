import {useI18n} from '../../../i18n/providers/I18nProvider'
import type {SectionId} from '../../lib/navigation'
import {Icon, type IconName} from '../atoms/Icon'

export interface SidebarItem {
  id: SectionId
  icon: IconName
}

interface SidebarProps {
  items: readonly SidebarItem[]
  active: SectionId
  onSelect: (id: SectionId) => void
}

/** App navigation. Shows icons only below ~1100px window width. */
export function Sidebar({items, active, onSelect}: SidebarProps) {
  const {t} = useI18n()
  return (
    <nav aria-label={t('nav.label')}
         className="no-drag shrink-0 w-[68px] min-[1100px]:w-[212px] flex flex-col gap-1 px-3 pb-6 pt-1">
      {items.map(({id, icon}, i) => {
        const selected = id === active
        const label = t(`nav.${id}`)
        const shortcut = t('nav.shortcut', {n: i + 1})
        return (
          <button key={id} onClick={() => onSelect(id)} aria-current={selected ? 'page' : undefined}
                  title={`${label} (${shortcut})`}
                  className={`relative flex items-center gap-3 h-10 px-3 rounded-xl text-sm transition-colors cursor-default
                    justify-center min-[1100px]:justify-start
                    ${selected ? 'bg-white/[0.07] ring-1 ring-white/10 text-text' : 'text-muted hover:bg-white/[0.04] hover:text-text'}`}>
            {selected && <span className="absolute left-0 top-2.5 bottom-2.5 w-[3px] rounded-full gradient-bg"/>}
            <Icon name={icon} size={18} className={selected ? 'text-blue' : undefined}/>
            <span className="hidden min-[1100px]:block flex-1 truncate text-left">{label}</span>
          </button>
        )
      })}
    </nav>
  )
}
