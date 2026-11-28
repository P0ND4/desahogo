import {useState} from 'react'
import type {AutoCleanFrequency, AutoCleanSettings, AutoCleanStatus} from '../../../shared/lib/types'
import {formatRunDate, parseTimeInput, scheduleSummary, timeInputValue, toggleSource, weekdayName} from '../lib/autoclean'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Checkbox} from '../../../shared/components/atoms/Checkbox'
import {Icon} from '../../../shared/components/atoms/Icon'
import {Switch} from '../../../shared/components/atoms/Switch'
import {Segmented} from '../../../shared/components/molecules/Segmented'
import {SettingRow} from './SettingRow'

export interface AutoCleanCardProps {
  settings: AutoCleanSettings
  status: AutoCleanStatus | null
  running: boolean
  onChange: (patch: Partial<AutoCleanSettings>) => void
  onRunNow: () => void
}

const RECENT_RUNS = 5
const FREQUENCIES: AutoCleanFrequency[] = ['daily', 'weekly', 'monthly']

const selectClass = `no-drag relative flex items-center h-9 pl-3 pr-8 rounded-xl bg-white/[0.06] ring-1 ring-white/10 text-sm`

function Select({label, value, options, onChange}: {
  label: string, value: number, options: {value: number, label: string}[], onChange: (v: number) => void
}) {
  return (
    <label className={selectClass}>
      <select aria-label={label} value={value} onChange={e => onChange(Number(e.target.value))}
              className="appearance-none bg-transparent outline-none cursor-default">
        {options.map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
      </select>
      <Icon name="chevronDown" size={12} className="absolute right-3 pointer-events-none text-muted"/>
    </label>
  )
}

/** Automatic cleanup: schedule, safe sources, next run, run now and recent runs. */
export function AutoCleanCard({settings: s, status, running, onChange, onRunNow}: AutoCleanCardProps) {
  const {t, locale} = useI18n()
  const [confirming, setConfirming] = useState(false)
  const sources = status?.sources ?? []
  const runs = (status?.runs ?? []).slice(0, RECENT_RUNS)
  const nothingSelected = s.sources.length === 0

  return (
    <section className="col-span-2 rounded-3xl bg-surface/80 ring-1 ring-white/5 px-6 py-5 min-w-0">
      <h2 className="flex items-center gap-2 text-xs uppercase tracking-wider text-muted">
        <Icon name="clock" size={14} className="text-purple"/>
        {t('autoClean.title')}
      </h2>
      <div className="mt-3 flex items-start gap-2.5 rounded-2xl bg-blue/[0.07] ring-1 ring-blue/15 px-3.5 py-2.5">
        <Icon name="shield" size={16} className="text-blue shrink-0 mt-0.5"/>
        <p className="text-xs leading-snug text-text/85">{t('autoClean.safety')}</p>
      </div>

      <div className="grid gap-6 grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)] mt-2">
        <div className="min-w-0 divide-y divide-white/5">
          <SettingRow title={t('autoClean.enabled')} hint={scheduleSummary(s, t, locale)}
                      control={<Switch checked={s.enabled} label={t('autoClean.enabled')}
                                       onChange={() => onChange({enabled: !s.enabled})}/>}/>
          <div className="py-3 flex flex-wrap items-center gap-3">
            <Segmented label={t('autoClean.frequency')} value={s.frequency}
                       options={FREQUENCIES.map(f => ({value: f, label: t(`autoClean.${f}`)}))}
                       onChange={frequency => onChange({frequency})}/>
            {s.frequency === 'weekly' && (
              <Select label={t('autoClean.weekday')} value={s.weekday} onChange={weekday => onChange({weekday})}
                      options={[1, 2, 3, 4, 5, 6, 0].map(d => ({value: d, label: weekdayName(d, locale)}))}/>
            )}
            {s.frequency === 'monthly' && (
              <Select label={t('autoClean.day')} value={s.day} onChange={day => onChange({day})}
                      options={Array.from({length: 28}, (_, i) => ({value: i + 1, label: t('autoClean.dayValue', {day: String(i + 1)})}))}/>
            )}
            <input type="time" aria-label={t('autoClean.time')} value={timeInputValue(s.hour, s.minute)}
                   onChange={e => {
                     const v = parseTimeInput(e.target.value)
                     if (v) onChange(v)
                   }}
                   className="no-drag h-9 rounded-xl bg-white/[0.06] ring-1 ring-white/10 px-3 text-sm tabular-nums
                              outline-none focus:ring-purple/60 [color-scheme:dark]"/>
          </div>
          <div className="pt-3">
            <div className="text-[11px] uppercase tracking-wider text-muted mb-2">{t('autoClean.sourcesTitle')}</div>
            <ul className="grid grid-cols-2 gap-x-4 gap-y-1">
              {sources.map(src => {
                const checked = s.sources.includes(src.id)
                const name = t(`autoClean.sources.${src.id}.name`)
                return (
                  <li key={src.id} className="flex items-start gap-2.5 py-1.5 min-w-0">
                    <span className="pt-0.5">
                      <Checkbox checked={checked} label={name}
                                onChange={() => onChange({sources: toggleSource(s.sources, src.id, sources)})}/>
                    </span>
                    <span className="min-w-0">
                      <span className="block text-sm leading-tight">{name}</span>
                      <span className="block text-[11px] text-muted leading-snug mt-0.5">
                        {t(`autoClean.sources.${src.id}.description`)}
                      </span>
                    </span>
                  </li>
                )
              })}
            </ul>
            {nothingSelected && <p className="text-xs text-pink mt-2">{t('autoClean.noSources')}</p>}
          </div>
        </div>

        <div className="min-w-0 flex flex-col gap-4">
          <div className="rounded-2xl bg-white/[0.03] ring-1 ring-white/[0.06] px-4 py-3">
            <div className="text-[11px] uppercase tracking-wider text-muted">{t('autoClean.nextRunLabel')}</div>
            <div className="text-sm font-medium mt-1">
              {s.enabled && status?.nextRunMs ? formatRunDate(status.nextRunMs, locale) : t('autoClean.off')}
            </div>
            {confirming ? (
              <div className="mt-3">
                <p className="text-xs text-text/85 leading-snug">{t('autoClean.confirm')}</p>
                <div className="flex gap-2 mt-2">
                  <Button variant="primary" size="sm" icon="trash" disabled={running}
                          onClick={() => { setConfirming(false); onRunNow() }}>
                    {t('autoClean.confirmButton')}
                  </Button>
                  <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>{t('autoClean.cancel')}</Button>
                </div>
              </div>
            ) : (
              <Button variant="secondary" size="sm" icon="broom" className="mt-3"
                      disabled={running || nothingSelected} onClick={() => setConfirming(true)}>
                {running ? t('autoClean.running') : t('autoClean.runNow')}
              </Button>
            )}
          </div>
          <div>
            <div className="text-[11px] uppercase tracking-wider text-muted mb-1">{t('autoClean.recentTitle')}</div>
            {runs.length === 0 ? (
              <p className="text-xs text-muted py-2">{t('autoClean.recentEmpty')}</p>
            ) : (
              <ul className="divide-y divide-white/5">
                {runs.map(r => (
                  <li key={`${r.atMs}-${r.trigger}`} className="py-2">
                    <div className="flex items-baseline justify-between gap-3">
                      <span className="text-sm">{formatRunDate(r.atMs, locale)}</span>
                      <span className="text-sm font-semibold tabular-nums gradient-text">
                        {formatBytes(r.freedBytes, locale)}
                      </span>
                    </div>
                    <div className="text-[11px] text-muted mt-0.5 tabular-nums">
                      {t(r.trigger === 'manual' ? 'autoClean.triggerManual' : 'autoClean.triggerScheduled')}
                      {' · '}{t('autoClean.items', {count: formatCount(r.items, locale)})}
                      {' · '}
                      <span className={r.failures > 0 ? 'text-pink' : ''}>
                        {t('autoClean.failures', {count: formatCount(r.failures, locale)})}
                      </span>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      </div>
    </section>
  )
}
