import type {AppDetail, InstalledApp} from '../../../shared/lib/types'
import {isPossibleLeftover, type UninstallTotals} from '../lib/uninstaller'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {AppChip} from './AppChip'
import {Button} from '../../../shared/components/atoms/Button'
import {Checkbox} from '../../../shared/components/atoms/Checkbox'
import {Icon, type IconName} from '../../../shared/components/atoms/Icon'

interface AppDetailPanelProps {
  /** The selected app from the list (shown while its leftovers load). */
  app: InstalledApp | null
  detail: AppDetail | null
  loading: boolean
  error: string | null
  home: string
  chosen: ReadonlySet<string>
  totals: UninstallTotals | null
  removing: boolean
  onToggle: (path: string) => void
  onReveal: (path: string) => void
  onUninstall: () => void
}

const KIND_ICONS: Record<string, IconName> = {
  support: 'appData', caches: 'caches', preferences: 'settings', containers: 'package', groupContainers: 'layers',
  savedState: 'clock', webData: 'globe', logs: 'logs', launchAgents: 'terminal',
}

/** The selected app's bundle and leftovers, what moving them frees and the Trash action. */
export function AppDetailPanel(props: AppDetailPanelProps) {
  const {app, detail, loading, error, home, chosen, totals, removing, onToggle, onReveal, onUninstall} = props
  const {t, locale} = useI18n()

  if (!app) {
    return (
      <section className="min-h-0 rounded-3xl gradient-border flex flex-col items-center justify-center text-center gap-3 px-8 py-12">
        <span className="size-14 rounded-2xl bg-purple/12 text-purple grid place-items-center">
          <Icon name="package" size={26}/>
        </span>
        <h2 className="text-lg font-semibold tracking-tight mt-1">{t('uninstaller.pickTitle')}</h2>
        <p className="text-xs text-muted leading-relaxed max-w-[280px]">{t('uninstaller.pickBody')}</p>
      </section>
    )
  }

  const shown = detail?.app ?? app
  const blocked = shown.running || !shown.removable
  return (
    <section className="min-h-0 flex flex-col rounded-3xl gradient-border overflow-hidden">
      <header className="relative px-5 pt-5 pb-4">
        <div className="pointer-events-none absolute -right-16 -top-16 size-48 rounded-full
                        bg-[radial-gradient(closest-side,rgba(155,114,203,0.3),transparent)]"/>
        <div className="relative flex items-start gap-3.5">
          <AppChip name={shown.name} bundleId={shown.bundleId} size="lg"/>
          <div className="flex-1 min-w-0">
            <h2 className="text-lg font-semibold tracking-tight truncate" title={shown.name}>{shown.name}</h2>
            <p className="text-[11px] text-muted truncate">
              {shown.version && <>{t('uninstaller.version', {version: shown.version})} · </>}
              <span className="font-mono">{shown.bundleId}</span>
            </p>
          </div>
        </div>
        {shown.running && (
          <p className="relative mt-3 text-xs flex items-start gap-2 rounded-xl bg-[#FDD663]/10 text-[#FDD663] px-3 py-2">
            <Icon name="alert" size={14} className="shrink-0 mt-px"/>{t('uninstaller.runningHint')}
          </p>
        )}
        {!shown.removable && (
          <p className="relative mt-3 text-xs flex items-start gap-2 rounded-xl bg-white/[0.05] text-muted px-3 py-2">
            <Icon name="lock" size={14} className="shrink-0 mt-px"/>{t('uninstaller.notRemovable')}
          </p>
        )}
      </header>

      <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin px-5 pb-4 flex flex-col gap-3">
        <div className="rounded-2xl bg-white/[0.03] ring-1 ring-white/5 flex items-center gap-3 px-3.5 py-2.5">
          <Checkbox checked disabled label={t('uninstaller.bundle')} onChange={() => {}}/>
          <div className="flex-1 min-w-0">
            <div className="text-sm">{t('uninstaller.bundle')}</div>
            <div className="text-[11px] text-muted truncate font-mono" title={shown.path}>{shortenPath(shown.path, home)}</div>
          </div>
          <span className="text-sm tabular-nums shrink-0">{shown.bytes < 0 ? '…' : formatBytes(shown.bytes, locale)}</span>
          <RevealButton path={shown.path} onReveal={onReveal}/>
        </div>

        <h3 className="text-[11px] uppercase tracking-wider text-muted mt-1 px-1">{t('uninstaller.leftoversTitle')}</h3>
        {loading ? (
          <div className="flex flex-col gap-1.5" aria-label={t('uninstaller.loadingLeftovers')}>
            {Array.from({length: 4}).map((_, i) => <div key={i} className="h-12 rounded-xl bg-white/[0.03] animate-pulse"/>)}
          </div>
        ) : error ? (
          <p className="text-xs text-pink px-1">{error}</p>
        ) : detail && detail.leftovers.length === 0 ? (
          <p className="text-xs text-muted px-1">{t('uninstaller.noLeftovers')}</p>
        ) : detail && (
          <ul className="rounded-2xl bg-white/[0.03] ring-1 ring-white/5 divide-y divide-white/5">
            {detail.leftovers.map(l => {
              const on = chosen.has(l.path)
              const kind = t(`uninstaller.kinds.${l.kind}`)
              return (
                <li key={l.path} className="flex items-center gap-3 px-3.5 py-2.5">
                  <Checkbox checked={on} disabled={removing} label={shortenPath(l.path, home)} onChange={() => onToggle(l.path)}/>
                  <Icon name={KIND_ICONS[l.kind] ?? 'folder'} size={15} className="text-muted shrink-0"/>
                  <div className="flex-1 min-w-0">
                    <div className={`text-sm truncate ${on ? '' : 'text-muted'}`}>
                      {kind}
                      {isPossibleLeftover(l) && (
                        <span className="ml-2 text-[11px] text-[#FDD663]" title={t('uninstaller.matchedByNameHint')}>
                          {t('uninstaller.matchedByName')}
                        </span>
                      )}
                    </div>
                    <div className="text-[11px] text-muted truncate font-mono" title={l.path}>{shortenPath(l.path, home)}</div>
                  </div>
                  <span className={`text-sm tabular-nums shrink-0 ${on ? '' : 'text-muted'}`}>{formatBytes(l.bytes, locale)}</span>
                  <RevealButton path={l.path} onReveal={onReveal}/>
                </li>
              )
            })}
          </ul>
        )}
      </div>

      <footer className="flex items-center gap-4 px-5 py-4 border-t border-white/5 bg-white/[0.02]">
        <div className="flex-1 min-w-0">
          <div className="text-[11px] uppercase tracking-wider text-muted">{t('uninstaller.toFree')}</div>
          <div className="text-xl font-semibold tabular-nums gradient-text">{formatBytes(totals?.bytes ?? 0, locale)}</div>
          <div className="text-[11px] text-muted tabular-nums">
            {t('uninstaller.leftoversLabel', {count: formatCount(totals?.leftovers ?? 0, locale)})}
          </div>
        </div>
        <Button variant="primary" size="sm" icon="trash" disabled={!detail || loading || removing || blocked}
                onClick={onUninstall} className="min-w-[150px]">
          {removing ? t('uninstaller.moving') : t('uninstaller.moveToTrash')}
        </Button>
      </footer>
    </section>
  )
}

function RevealButton({path, onReveal}: {path: string, onReveal: (path: string) => void}) {
  const {t} = useI18n()
  return (
    <button onClick={() => onReveal(path)} title={t('uninstaller.showInFinder')} aria-label={t('uninstaller.showInFinder')}
            className="no-drag size-7 grid place-items-center rounded-full text-muted hover:text-text hover:bg-white/5 cursor-default shrink-0">
      <Icon name="folder" size={14}/>
    </button>
  )
}
