import {useState} from 'react'
import type {CleanPreview, CleanResult} from '../../lib/types'
import {formatBytes, formatCount, shortenPath} from '../../lib/format'
import {useI18n} from '../../i18n/I18nProvider'
import {Button} from '../atoms/Button'
import {Icon} from '../atoms/Icon'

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
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/50 backdrop-blur-sm">
      <div className="w-[580px] max-w-[92vw] max-h-[86vh] flex flex-col rounded-3xl bg-surface ring-1 ring-white/10 shadow-2xl">
        <div className="flex items-start gap-4 px-6 pt-6">
          <div className="size-11 rounded-2xl gradient-bg grid place-items-center text-white glow shrink-0">
            <Icon name="broom" size={22}/>
          </div>
          <div className="flex-1">
            <h2 className="text-lg font-semibold">{t('clean.title')}</h2>
            <p className="text-sm text-muted mt-0.5">{t('clean.description')}</p>
          </div>
          <button onClick={onClose} className="no-drag text-muted hover:text-text cursor-default"
                  title={t('clean.close')} aria-label={t('clean.close')}>
            <Icon name="close"/>
          </button>
        </div>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-6 py-5">
          {phase === 'loading' && <div className="py-14 text-center text-sm text-muted">{t('clean.measuring')}</div>}

          {(phase === 'preview' || phase === 'running') && preview && (
            <ul className="space-y-1.5">
              {preview.targets.map(tg => {
                const empty = tg.items === 0
                return (
                  <li key={tg.id}>
                    <label className={`no-drag flex items-center gap-3 rounded-2xl px-3 py-2.5 transition-colors
                      ${empty ? 'opacity-40' : 'hover:bg-white/[0.04]'}`}>
                      <input type="checkbox" className="accent-[#9B72CB] size-4" checked={selected.has(tg.id)}
                             disabled={empty || phase === 'running'} onChange={() => onToggle(tg.id)}/>
                      <div className="flex-1 min-w-0">
                        <div className="text-sm">{label(tg.id, 'name', tg.name)}</div>
                        <div className="text-xs text-muted truncate">
                          {label(tg.id, 'description', tg.description)} · {shortenPath(tg.path, home)}
                        </div>
                      </div>
                      <span className="text-sm tabular-nums">{formatBytes(tg.bytes, locale)}</span>
                    </label>
                  </li>
                )
              })}
            </ul>
          )}

          {phase === 'done' && result && (
            <div className="py-6 text-center">
              <div className="text-sm text-muted">{t('clean.movedTitle')}</div>
              <div className="text-5xl font-semibold gradient-text mt-2 tabular-nums">{formatBytes(result.movedBytes, locale)}</div>
              <div className="text-sm text-muted mt-2">{t('clean.movedItems', {count: formatCount(result.movedItems, locale)})}</div>
              {result.failures.length > 0 && (
                <p className="text-xs text-muted mt-4">{t('clean.skipped', {count: formatCount(result.failures.length, locale)})}</p>
              )}
              <div className="mt-6 rounded-2xl bg-surface-2/70 px-4 py-3 text-sm text-left flex items-center gap-3">
                <Icon name="trash" className="text-muted shrink-0"/>
                <span className="flex-1 text-muted">{t('clean.emptyHint')}</span>
                <Button size="sm" variant={confirmEmpty ? 'danger' : 'secondary'}
                        onClick={() => (confirmEmpty ? onEmptyTrash() : setConfirmEmpty(true))}>
                  {confirmEmpty ? t('clean.confirmEmpty') : t('clean.emptyTrash')}
                </Button>
              </div>
            </div>
          )}

          {error && <p className="text-pink text-sm mt-3">{error}</p>}
        </div>

        <div className="flex items-center gap-3 px-6 py-4 border-t border-white/5">
          {phase === 'done' ? (
            <>
              <div className="flex-1"/>
              <Button variant="secondary" onClick={onClose}>{t('clean.done')}</Button>
            </>
          ) : (
            <>
              <div className="flex-1 text-sm">
                <span className="text-muted">{t('clean.selected')} </span>
                <span className="font-semibold tabular-nums">{formatBytes(selectedBytes, locale)}</span>
              </div>
              <Button variant="ghost" onClick={onClose}>{t('clean.cancel')}</Button>
              <Button variant="primary" icon="broom" onClick={onRun}
                      disabled={phase !== 'preview' || selected.size === 0 || selectedBytes === 0}>
                {phase === 'running' ? t('clean.running') : t('clean.run')}
              </Button>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
