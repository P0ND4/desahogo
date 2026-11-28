import type {InstalledApp} from '../../../shared/lib/types'
import {formatBytes} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {AppChip} from './AppChip'

interface AppRowProps {
  app: InstalledApp
  selected: boolean
  onSelect: () => void
}

/** One installed app: chip, name, version, last use and size. */
export function AppRow({app, selected, onSelect}: AppRowProps) {
  const {t, locale} = useI18n()
  const used = app.lastUsedMs > 0
    ? t('uninstaller.lastUsed', {date: new Intl.DateTimeFormat(locale, {dateStyle: 'medium'}).format(app.lastUsedMs)})
    : t('uninstaller.lastUsedUnknown')
  return (
    <li>
      <button onClick={onSelect} aria-pressed={selected}
              className={`no-drag w-full flex items-center gap-3 px-3 py-2.5 rounded-2xl text-left cursor-default transition-colors
                ${selected ? 'bg-white/[0.07] ring-1 ring-white/10' : 'hover:bg-white/[0.04]'}`}>
        <AppChip name={app.name} bundleId={app.bundleId}/>
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 min-w-0">
            <span className="text-sm font-medium truncate" title={app.name}>{app.name}</span>
            {app.version && <span className="text-[11px] text-muted shrink-0">{app.version}</span>}
            {app.running && (
              <span className="shrink-0 inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-[#FDD663] bg-[#FDD663]/10 px-2 py-0.5 rounded-md">
                <span className="size-1.5 rounded-full bg-current"/>{t('uninstaller.running')}
              </span>
            )}
          </div>
          <div className="text-[11px] text-muted truncate mt-0.5">{used}</div>
        </div>
        <span className="text-sm tabular-nums shrink-0 text-right w-20">
          {app.bytes < 0
            ? <span className="inline-block h-3 w-14 rounded bg-white/[0.07] animate-pulse align-middle"/>
            : formatBytes(app.bytes, locale)}
        </span>
      </button>
    </li>
  )
}
