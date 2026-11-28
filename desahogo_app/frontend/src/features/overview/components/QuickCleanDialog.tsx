import {useState} from 'react'
import type {CleanPreview, CleanResult} from '../../../shared/lib/types'
import {formatBytes, formatCount, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon, type IconName} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'
import {Switch} from '../../../shared/components/atoms/Switch'

export type CleanPhase = 'loading' | 'preview' | 'running' | 'done'

interface QuickCleanDialogProps {
  phase: CleanPhase
  preview: CleanPreview | null
  selected: Set<string>
  result: CleanResult | null
  home: string
  error: string | null
  onToggle: (id: string) => void
  onRun: () => void
  onEmptyTrash: () => void
  onClose: () => void
}

/** Visual identity of each quick clean target. */
const targetLook: Record<string, { icon: IconName; color: string }> = {
  user_caches: {icon: 'caches', color: '#9B72CB'},
  user_logs: {icon: 'logs', color: '#B07FD0'},
  xcode_derived: {icon: 'developer', color: '#D96570'},
  simulator_cache: {icon: 'backups', color: '#4285F4'},
  npm_cache: {icon: 'archives', color: '#E8817A'},
  gradle_cache: {icon: 'appData', color: '#34A853'},
}

const SKIPPED_LIMIT = 4

export function QuickCleanDialog(props: QuickCleanDialogProps) {
  const {phase, preview, selected, result, home, error, onToggle, onRun, onEmptyTrash, onClose} = props
  const {t, locale} = useI18n()
  const [confirmEmpty, setConfirmEmpty] = useState(false)
  const selectedBytes = preview?.targets.filter(tg => selected.has(tg.id)).reduce((s, tg) => s + tg.bytes, 0) ?? 0
  const label = (id: string, field: 'name' | 'description', fallback: string) => {
    const key = `targets.${id}.${field}`
    const text = t(key)
    return text === key ? fallback : text
  }

  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/55 backdrop-blur-md">
      <div className="w-[760px] max-w-[94vw] max-h-[90vh] flex flex-col rounded-[28px] bg-surface ring-1 ring-white/10
                      shadow-2xl overflow-hidden">
        <header className="relative px-7 pt-7 pb-5">
          <div className="pointer-events-none absolute -top-24 left-1/2 -translate-x-1/2 h-48 w-[520px] rounded-full
                          bg-[radial-gradient(closest-side,rgba(155,114,203,0.25),transparent)]"/>
          <div className="relative flex items-start gap-4">
            <div className="size-12 rounded-2xl gradient-bg grid place-items-center text-white glow shrink-0">
              <Icon name="broom" size={24}/>
            </div>
            <div className="flex-1">
              <h2 className="text-xl font-semibold tracking-tight">{t('clean.title')}</h2>
              <p className="text-sm text-muted mt-1">{t('clean.description')}</p>
            </div>
            {phase !== 'done' && (
              <div className="text-right shrink-0">
                <div className="text-[11px] uppercase tracking-wider text-muted">{t('clean.freeable')}</div>
                <div className="text-3xl font-semibold gradient-text tabular-nums">{formatBytes(preview?.totalBytes ?? 0, locale)}</div>
              </div>
            )}
            <button onClick={onClose} className="no-drag text-muted hover:text-text cursor-default -mr-1"
                    title={t('clean.close')} aria-label={t('clean.close')}>
              <Icon name="close"/>
            </button>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-7 pb-5">
          {phase === 'loading' && (
            <div className="grid grid-cols-2 gap-3">
              {Array.from({length: 6}).map((_, i) => (
                <div key={i} className="h-[92px] rounded-2xl bg-white/[0.04] animate-pulse"/>
              ))}
              <p className="col-span-2 text-center text-sm text-muted pt-2">{t('clean.measuring')}</p>
            </div>
          )}

          {(phase === 'preview' || phase === 'running') && preview && (
            <div className="grid grid-cols-2 gap-3">
              {preview.targets.map(tg => {
                const empty = tg.items === 0
                const on = selected.has(tg.id)
                const look = targetLook[tg.id] ?? {icon: 'folder' as IconName, color: '#9AA0A6'}
                return (
                  <div key={tg.id}
                       className={`rounded-2xl p-4 flex flex-col gap-3 ring-1 transition-colors
                         ${on && !empty ? 'bg-white/[0.06] ring-purple/40' : 'bg-white/[0.03] ring-white/5'}
                         ${empty ? 'opacity-50' : ''}`}>
                    <div className="flex items-start gap-3">
                      <IconChip icon={look.icon} color={look.color} size="sm"/>
                      <div className="flex-1 min-w-0">
                        <div className="text-sm font-medium truncate">{label(tg.id, 'name', tg.name)}</div>
                        <div className="text-xs text-muted truncate" title={tg.path}>{shortenPath(tg.path, home)}</div>
                      </div>
                      <Switch checked={on && !empty} disabled={empty || phase === 'running'}
                              label={label(tg.id, 'name', tg.name)} onChange={() => onToggle(tg.id)}/>
                    </div>
                    <div className="flex items-end justify-between gap-3">
                      <span className="text-xs text-muted leading-snug line-clamp-2">{label(tg.id, 'description', tg.description)}</span>
                      <div className="text-right shrink-0">
                        <div className="text-base font-semibold tabular-nums">
                          {empty ? t('clean.alreadyClean') : formatBytes(tg.bytes, locale)}
                        </div>
                        {!empty && (
                          <div className="text-[11px] text-muted tabular-nums">
                            {t('clean.targetItems', {count: formatCount(tg.items, locale)})}
                          </div>
                        )}
                      </div>
                    </div>
                  </div>
                )
              })}
            </div>
          )}

          {phase === 'done' && result && (
            <div className="py-4 flex flex-col items-center text-center">
              <div className="size-16 rounded-full gradient-bg grid place-items-center text-white glow">
                <Icon name="check" size={30}/>
              </div>
              <div className="text-sm text-muted mt-5">{t('clean.movedTitle')}</div>
              <div className="text-5xl font-semibold gradient-text mt-1 tabular-nums">{formatBytes(result.movedBytes, locale)}</div>
              <div className="text-sm text-muted mt-2">{t('clean.movedItems', {count: formatCount(result.movedItems, locale)})}</div>

              {result.failures.length > 0 && (
                <div className="w-full mt-6 rounded-2xl bg-white/[0.04] px-4 py-3 text-left">
                  <div className="text-xs text-muted">{t('clean.skipped', {count: formatCount(result.failures.length, locale)})}</div>
                  <ul className="mt-2 space-y-1">
                    {result.failures.slice(0, SKIPPED_LIMIT).map(f => (
                      <li key={f.path} className="text-xs font-mono text-text/70 truncate" title={f.reason}>
                        {shortenPath(f.path, home)}
                      </li>
                    ))}
                  </ul>
                  {result.failures.length > SKIPPED_LIMIT && (
                    <div className="text-xs text-muted mt-1">
                      {t('clean.skippedMore', {count: formatCount(result.failures.length - SKIPPED_LIMIT, locale)})}
                    </div>
                  )}
                </div>
              )}

              <div className="w-full mt-4 rounded-2xl bg-white/[0.04] px-4 py-3 text-sm text-left flex items-center gap-3">
                <Icon name="trash" className="text-muted shrink-0"/>
                <span className="flex-1 text-muted text-xs">{t('clean.emptyHint')}</span>
                <Button size="sm" variant={confirmEmpty ? 'danger' : 'secondary'}
                        onClick={() => (confirmEmpty ? onEmptyTrash() : setConfirmEmpty(true))}>
                  {confirmEmpty ? t('clean.confirmEmpty') : t('clean.emptyTrash')}
                </Button>
              </div>
            </div>
          )}

          {error && <p className="text-pink text-sm mt-3">{error}</p>}
        </div>

        <footer className="flex items-center gap-4 px-7 py-4 border-t border-white/5 bg-white/[0.02]">
          {phase === 'done' ? (
            <>
              <div className="flex-1"/>
              <Button variant="secondary" onClick={onClose}>{t('clean.done')}</Button>
            </>
          ) : (
            <>
              <div className="flex-1 flex items-center gap-2 text-xs text-muted min-w-0">
                <Icon name="shield" size={15} className="text-blue shrink-0"/>
                <span className="leading-snug">{t('clean.safeNote')}</span>
              </div>
              <div className="text-right">
                <div className="text-[11px] text-muted">{t('clean.selected')}</div>
                <div className="text-sm font-semibold tabular-nums">{formatBytes(selectedBytes, locale)}</div>
              </div>
              <Button variant="ghost" onClick={onClose}>{t('clean.cancel')}</Button>
              <Button variant="primary" icon="broom" onClick={onRun}
                      disabled={phase !== 'preview' || selected.size === 0 || selectedBytes === 0}>
                {phase === 'running' ? t('clean.running') : t('clean.run')}
              </Button>
            </>
          )}
        </footer>
      </div>
    </div>
  )
}
