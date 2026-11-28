import type {Crumb} from '../lib/spacemap'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon} from '../../../shared/components/atoms/Icon'

interface SpaceBreadcrumbsProps {
  crumbs: Crumb[]
  canGoUp: boolean
  isHome: boolean
  onNavigate: (path: string) => void
  onUp: () => void
  onHome: () => void
}

/** Up and Home buttons plus the path from the disk to the current folder. */
export function SpaceBreadcrumbs({crumbs, canGoUp, isHome, onNavigate, onUp, onHome}: SpaceBreadcrumbsProps) {
  const {t} = useI18n()
  const btn = 'no-drag h-8 inline-flex items-center gap-1.5 rounded-full px-3 text-xs font-medium cursor-default transition-colors'
  return (
    <nav aria-label={t('spaceMap.breadcrumbs')} className="flex items-center gap-2 min-w-0">
      <button onClick={onUp} disabled={!canGoUp} title={t('spaceMap.upHint')} aria-label={t('spaceMap.up')}
              className={`${btn} size-8 justify-center px-0 bg-surface-2 border border-line text-text hover:bg-[#333537] disabled:opacity-40`}>
        <Icon name="chevronRight" size={18} className="rotate-180"/>
      </button>
      <button onClick={onHome} aria-pressed={isHome}
              className={`${btn} border ${isHome ? 'bg-blue/15 border-blue/30 text-blue' : 'bg-surface-2 border-line text-muted hover:text-text'}`}>
        <Icon name="home" size={14}/>{t('spaceMap.home')}
      </button>
      <ol className="flex items-center min-w-0 overflow-hidden text-sm">
        {crumbs.map((c, i) => {
          const last = i === crumbs.length - 1
          // Long paths keep the root and the last folders; the middle collapses first.
          const collapsible = !last && i > 0 && i < crumbs.length - 3
          return (
            <li key={c.path} className={`flex items-center min-w-0 ${collapsible ? 'shrink-[4]' : 'shrink'}`}>
              {i > 0 && <Icon name="chevronRight" size={13} className="mx-0.5 text-muted/60 shrink-0"/>}
              <button onClick={() => onNavigate(c.path)} disabled={last} title={c.path}
                      className={`no-drag min-w-0 truncate rounded-md px-1.5 py-0.5 cursor-default
                        ${last ? 'text-text font-medium' : 'text-muted hover:text-text hover:bg-white/5'}`}>
                {c.isRoot ? t('spaceMap.root') : c.name}
              </button>
            </li>
          )
        })}
      </ol>
    </nav>
  )
}
