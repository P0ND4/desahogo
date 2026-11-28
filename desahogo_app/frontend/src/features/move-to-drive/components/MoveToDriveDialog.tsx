import type {ExternalVolume, MoveProgress, MoveResult} from '../../../shared/lib/types'
import {moveFraction, moveTotals, spaceNeeded, usedFraction, volumeBlock, type MoveCandidate} from '../lib/move'
import {formatBytes, formatCount, formatPercent, shortenPath} from '../../../shared/lib/format'
import type {MoveStage} from '../hooks/useMoveToDrive'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import {Bar} from '../../../shared/components/atoms/Bar'

interface MoveToDriveDialogProps {
  items: MoveCandidate[]
  home: string
  stage: MoveStage
  volumes: ExternalVolume[]
  selected: string | null
  progress: MoveProgress | null
  result: MoveResult | null
  error: string | null
  onSelect: (mount: string) => void
  onStart: (mount: string) => void
  onStop: () => void
  onReload: () => void
  onClose: () => void
}

const LIST_LIMIT = 4

/** Choose a drive, follow the verified copy and see what moved. */
export function MoveToDriveDialog(p: MoveToDriveDialogProps) {
  const {t, locale} = useI18n()
  const totals = moveTotals(p.items)
  const volume = p.volumes.find(v => v.mount === p.selected) ?? null
  const volumeName = (mount: string) => p.volumes.find(v => v.mount === mount)?.name ?? mount.split('/').pop() ?? mount
  const busy = p.stage === 'moving'

  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/55 backdrop-blur-md" role="dialog" aria-modal="true"
         aria-labelledby="move-title">
      <div className="w-[580px] max-w-[94vw] max-h-[90vh] flex flex-col rounded-[28px] bg-surface ring-1 ring-white/10 shadow-2xl overflow-hidden">
        <header className="relative px-7 pt-7 pb-4">
          <div className="pointer-events-none absolute -top-24 left-1/2 -translate-x-1/2 h-48 w-[420px] rounded-full
                          bg-[radial-gradient(closest-side,rgba(66,133,244,0.22),transparent)]"/>
          <div className="relative flex items-start gap-4">
            <div className="size-12 rounded-2xl bg-blue/15 text-blue grid place-items-center shrink-0">
              <Icon name="drive" size={24}/>
            </div>
            <div className="flex-1 min-w-0">
              <h2 id="move-title" className="text-xl font-semibold tracking-tight">{t('move.title')}</h2>
              <p className="text-sm text-muted mt-1">{t('move.subtitle')}</p>
            </div>
            {!busy && (
              <button onClick={p.onClose} className="no-drag text-muted hover:text-text cursor-default -mr-1"
                      title={t('move.close')} aria-label={t('move.close')}>
                <Icon name="close"/>
              </button>
            )}
          </div>
        </header>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-7 pb-5 flex flex-col gap-3">
          <div className="rounded-2xl bg-white/[0.04] px-4 py-3">
            <div className="flex items-center justify-between gap-3">
              <span className="text-sm">
                {totals.count === 1 ? t('move.summaryOne') : t('move.summary', {count: formatCount(totals.count, locale)})}
              </span>
              <span className="text-sm font-semibold tabular-nums">{formatBytes(totals.bytes, locale)}</span>
            </div>
            <ul className="mt-2 text-xs font-mono text-text/80 space-y-0.5">
              {p.items.slice(0, LIST_LIMIT).map(i => <li key={i.path} className="truncate" title={i.path}>{shortenPath(i.path, p.home)}</li>)}
              {p.items.length > LIST_LIMIT && (
                <li className="text-muted font-sans">{t('move.more', {count: formatCount(p.items.length - LIST_LIMIT, locale)})}</li>
              )}
            </ul>
          </div>

          {p.stage === 'loading' && (
            <p className="py-6 text-center text-sm text-muted inline-flex items-center justify-center gap-2">
              <Icon name="refresh" size={15} className="animate-spin-slow"/>{t('move.loading')}
            </p>
          )}

          {p.stage === 'choose' && p.volumes.length === 0 && (
            <div className="rounded-2xl ring-1 ring-white/5 px-5 py-6 text-center flex flex-col items-center gap-2">
              <span className="size-11 rounded-2xl bg-white/[0.05] text-muted grid place-items-center"><Icon name="drive" size={20}/></span>
              <h3 className="text-sm font-semibold">{t('move.noneTitle')}</h3>
              <p className="text-xs text-muted max-w-sm">{t('move.noneBody')}</p>
              <Button variant="secondary" size="sm" icon="refresh" onClick={p.onReload} className="mt-1">{t('move.retry')}</Button>
            </div>
          )}

          {p.stage === 'choose' && p.volumes.length > 0 && (
            <fieldset className="flex flex-col gap-2">
              <legend className="text-[11px] uppercase tracking-wider text-muted mb-1">{t('move.destination')}</legend>
              {p.volumes.map(v => {
                const block = volumeBlock(v, totals)
                const active = v.mount === p.selected
                return (
                  <label key={v.mount}
                         className={`no-drag flex gap-3 rounded-2xl px-4 py-3 ring-1 transition-colors cursor-default
                           ${block ? 'opacity-60 ring-white/5' : active ? 'bg-blue/10 ring-blue/50' : 'ring-white/5 hover:bg-white/[0.04]'}`}>
                    <input type="radio" name="move-volume" className="mt-1 accent-[#4285F4]" checked={active} disabled={!!block}
                           onChange={() => p.onSelect(v.mount)}/>
                    <span className="flex-1 min-w-0">
                      <span className="flex items-baseline justify-between gap-3">
                        <span className="text-sm font-medium truncate">{v.name}</span>
                        <span className="text-[11px] text-muted shrink-0">
                          {v.network ? t('move.network') : t('move.format', {fs: v.fsType.toUpperCase()})}
                        </span>
                      </span>
                      <span className="block mt-2"><Bar percent={usedFraction(v) * 100} color="#4285F4" height={4}/></span>
                      <span className="block text-[11px] text-muted tabular-nums mt-1">
                        {t('move.free', {free: formatBytes(v.freeBytes, locale), total: formatBytes(v.totalBytes, locale)})}
                      </span>
                      {block && (
                        <span className="block text-[11px] text-pink mt-1">
                          {block === 'space'
                            ? t('move.blocked.space', {needed: formatBytes(spaceNeeded(totals.bytes), locale)})
                            : t('move.blocked.tooLarge')}
                        </span>
                      )}
                      {v.warnings.map(w => (
                        <span key={w} className="flex items-start gap-1.5 text-[11px] text-[#FDD663]/90 mt-1">
                          <Icon name="alert" size={12} className="shrink-0 mt-px"/>{t(`move.warnings.${w}`)}
                        </span>
                      ))}
                    </span>
                  </label>
                )
              })}
            </fieldset>
          )}

          {busy && <MoveProgressView progress={p.progress} home={p.home}/>}

          {(p.stage === 'done' || p.stage === 'cancelled') && p.result && (
            <MoveResultView result={p.result} stage={p.stage} home={p.home} volumeName={volumeName(p.result.volume)}/>
          )}

          {p.stage === 'error' && (
            <div className="rounded-2xl bg-pink/10 ring-1 ring-pink/20 px-4 py-3">
              <h3 className="text-sm font-semibold text-pink">{t('move.errorTitle')}</h3>
              <p className="text-xs text-text/80 mt-1">{p.error}</p>
            </div>
          )}

          {(p.stage === 'choose' || p.stage === 'loading') && (
            <p className="text-[11px] text-muted flex items-start gap-1.5">
              <Icon name="shield" size={13} className="text-blue shrink-0 mt-px"/>{t('move.safety')}
            </p>
          )}
        </div>

        <footer className="flex items-center justify-end gap-3 px-7 py-4 border-t border-white/5 bg-white/[0.02]">
          {busy ? (
            <>
              <span className="flex-1 text-[11px] text-muted">{t('move.stopNote')}</span>
              <Button variant="danger" onClick={p.onStop}>{t('move.stop')}</Button>
            </>
          ) : p.stage === 'choose' || p.stage === 'loading' ? (
            <>
              <Button variant="ghost" onClick={p.onClose}>{t('move.cancel')}</Button>
              {p.volumes.length > 0 && (
                <Button variant="primary" icon="drive" disabled={!volume} onClick={() => volume && p.onStart(volume.mount)}>
                  {t('move.start', {volume: volume?.name ?? '…'})}
                </Button>
              )}
            </>
          ) : (
            <Button variant="secondary" onClick={p.onClose}>{t('move.close')}</Button>
          )}
        </footer>
      </div>
    </div>
  )
}

function MoveProgressView({progress, home}: {progress: MoveProgress | null; home: string}) {
  const {t, locale} = useI18n()
  const fraction = progress ? moveFraction(progress) : 0
  const name = progress?.currentPath ? shortenPath(progress.currentPath, home) : '…'
  return (
    <div className="rounded-2xl ring-1 ring-white/5 px-4 py-4 flex flex-col gap-2">
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-sm truncate" title={progress?.currentPath}>{t('move.copying', {name})}</span>
        <span className="text-sm font-semibold tabular-nums shrink-0">{formatPercent(fraction, locale)}</span>
      </div>
      <Bar percent={fraction * 100} color="#4285F4" height={6}/>
      {progress && (
        <div className="flex items-baseline justify-between gap-3 text-[11px] text-muted tabular-nums">
          <span>{t('move.item', {index: formatCount(Math.min(progress.itemIndex + 1, progress.itemCount), locale),
            count: formatCount(progress.itemCount, locale)})}</span>
          <span>{t('move.bytes', {copied: formatBytes(progress.bytesCopied, locale), verified: formatBytes(progress.bytesVerified, locale),
            total: formatBytes(progress.bytesTotal, locale)})}</span>
        </div>
      )}
    </div>
  )
}

function MoveResultView({result, stage, home, volumeName}: {result: MoveResult; stage: MoveStage; home: string; volumeName: string}) {
  const {t, locale} = useI18n()
  const ok = stage === 'done' && result.failures.length === 0 && result.moved.length > 0
  return (
    <div className="flex flex-col gap-3">
      <div className={`rounded-2xl px-4 py-3 ring-1 ${ok ? 'bg-[#34A853]/10 ring-[#34A853]/25' : 'bg-white/[0.04] ring-white/5'}`}>
        <h3 className="text-sm font-semibold flex items-center gap-2">
          <Icon name={ok ? 'check' : 'alert'} size={15} className={ok ? 'text-[#34A853]' : 'text-[#FDD663]'}/>
          {stage === 'cancelled' ? t('move.cancelledTitle') : t('move.doneTitle', {volume: volumeName})}
        </h3>
        <p className="text-xs text-text/80 mt-1">
          {stage === 'cancelled' ? t('move.cancelledBody')
            : result.moved.length === 1
              ? t('move.doneBodyOne', {size: formatBytes(result.movedBytes, locale)})
              : result.moved.length > 0
              ? t('move.doneBody', {count: formatCount(result.moved.length, locale), size: formatBytes(result.movedBytes, locale)})
              : t('move.doneNone')}
        </p>
      </div>
      {result.failures.length > 0 && (
        <div className="rounded-2xl ring-1 ring-pink/20 px-4 py-3">
          <h4 className="text-xs font-semibold text-pink">{t('move.failures', {count: formatCount(result.failures.length, locale)})}</h4>
          <ul className="mt-1.5 space-y-1.5 text-[11px]">
            {result.failures.map(f => (
              <li key={f.path}>
                <span className="block font-mono truncate text-text/85" title={f.path}>{shortenPath(f.path, home)}</span>
                <span className="block text-muted">{f.reason}</span>
                {f.destination && <span className="block text-muted">{t('move.keptCopy', {path: f.destination})}</span>}
              </li>
            ))}
          </ul>
        </div>
      )}
      {result.warnings.length > 0 && (
        <p className="text-[11px] text-muted">{t('move.warningsCount', {count: formatCount(result.warnings.length, locale)})}</p>
      )}
    </div>
  )
}
