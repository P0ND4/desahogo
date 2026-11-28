import type {DuplicateProgress} from '../../../shared/lib/types'
import {durationParts, formatBytes, formatCount, formatPercent, shortenPath} from '../../../shared/lib/format'
import {duplicateFraction} from '../lib/duplicates'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useNow} from '../../../shared/hooks/useNow'
import {Bar} from '../../../shared/components/atoms/Bar'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import {Stat} from '../../../shared/components/molecules/Stat'

interface DuplicatesProgressViewProps {
  progress: DuplicateProgress | null
  startedAt: number | null
  home: string
  onCancel: () => void
}

const PHASES = ['listing', 'comparing', 'hashing'] as const

/** Live progress of the duplicate scan: phase steps, bar, counters and cancel. */
export function DuplicatesProgressView({progress, startedAt, home, onCancel}: DuplicatesProgressViewProps) {
  const {t, locale} = useI18n()
  const now = useNow()
  const phase = progress?.phase ?? 'listing'
  const current = Math.max(0, PHASES.indexOf(phase as (typeof PHASES)[number]))
  const fraction = progress ? duplicateFraction(progress) : null
  const {m, s} = durationParts(startedAt ? Math.max(0, now - startedAt) : 0)

  return (
    <div className="flex-1 min-h-0 flex items-center justify-center px-6 pb-6">
      <section className="w-full max-w-[760px] rounded-3xl bg-surface/80 ring-1 ring-white/5 p-8">
        <div className="flex items-center gap-4">
          <span className="size-12 rounded-2xl gradient-border grid place-items-center glow shrink-0">
            <Icon name="copy" size={22} className="text-purple"/>
          </span>
          <div className="flex-1 min-w-0">
            <h2 className="text-2xl font-semibold tracking-tight">
              {t('duplicates.scanningTitle')} <span className="gradient-text">{t('duplicates.scanningAccent')}</span>
            </h2>
            <p className="text-xs text-muted mt-1">{t(`duplicates.phases.${phase}`)}</p>
          </div>
          <div className="text-3xl font-semibold tabular-nums">{fraction === null ? '' : formatPercent(fraction, locale)}</div>
        </div>

        <ol className="grid grid-cols-3 gap-2 mt-6">
          {PHASES.map((p, i) => {
            const done = i < current || phase === 'done'
            const active = i === current && phase !== 'done'
            return (
              <li key={p} className={`flex items-center gap-2 rounded-xl px-3 py-2 text-xs
                ${active ? 'bg-purple/10 text-text ring-1 ring-purple/30' : done ? 'bg-white/[0.04] text-text' : 'bg-white/[0.02] text-muted'}`}>
                <span className={`size-5 rounded-full grid place-items-center shrink-0
                  ${done ? 'gradient-bg text-white' : active ? 'ring-1 ring-purple text-purple' : 'ring-1 ring-white/15'}`}>
                  {done ? <Icon name="check" size={11} strokeWidth={3}/> : <span className="text-[10px]">{i + 1}</span>}
                </span>
                <span className="truncate">{t(`duplicates.phases.${p}`)}</span>
              </li>
            )
          })}
        </ol>

        <div className="mt-5">
          {fraction === null ? <div className="h-1.5 rounded-full shimmer opacity-80"/> :
            <Bar percent={fraction * 100} height={6}/>}
        </div>

        <div className="mt-5 rounded-2xl bg-white/[0.04] px-4 py-3">
          <div className="text-[11px] uppercase tracking-wider text-muted">{t('duplicates.current')}</div>
          <div className="text-xs mt-1 truncate font-mono text-text/80 h-4" title={progress?.currentPath}>
            {progress?.currentPath ? shortenPath(progress.currentPath, home) : t('scan.starting')}
          </div>
        </div>

        <div className="grid grid-cols-2 gap-x-6 gap-y-4 pt-5 mt-5 border-t border-white/5">
          <Stat icon="file" label={t('duplicates.filesExamined')} value={formatCount(progress?.filesExamined ?? 0, locale)}/>
          <Stat icon="search" label={t('duplicates.compared')} value={t('duplicates.comparedValue', {
            count: formatCount(progress?.compared ?? 0, locale), total: formatCount(progress?.candidates ?? 0, locale),
          })}/>
          <Stat icon="layers" label={t('duplicates.hashed')} value={t('duplicates.hashedValue', {
            done: formatBytes(progress?.bytesHashed ?? 0, locale), total: formatBytes(progress?.bytesToHash ?? 0, locale),
          })}/>
          <Stat icon="clock" label={t('duplicates.elapsed')}
                value={m > 0 ? t('duration.minutes', {m, s}) : t('duration.seconds', {s})}/>
        </div>

        <div className="flex justify-center mt-6">
          <Button variant="ghost" size="sm" onClick={onCancel}>{t('duplicates.cancel')}</Button>
        </div>
      </section>
    </div>
  )
}
