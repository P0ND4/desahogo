import type {ReactNode} from 'react'
import type {Settings} from '../../../shared/lib/types'
import {clampThreshold, THRESHOLD_MAX, THRESHOLD_MIN} from '../../../shared/lib/settings'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon, type IconName} from '../../../shared/components/atoms/Icon'
import {Slider} from './Slider'
import {Switch} from '../../../shared/components/atoms/Switch'
import {SettingRow} from './SettingRow'
import {AlertPreview} from './AlertPreview'

export interface SettingsPanelProps {
  settings: Settings
  /** Formatted current free space, if known. */
  freeNow: string | null
  belowThreshold: boolean
  rearmMargin: string
  preview: {title: string, body: string}
  testing: boolean
  language: string
  languages: {code: string, name: string}[]
  onChange: <K extends keyof Settings>(key: K, value: Settings[K]) => void
  onLanguage: (code: string) => void
  onTestAlert: () => void
  onOpenNotificationSettings: () => void
  /** The automatic cleanup card, shown across both columns. */
  autoClean?: ReactNode
}

function Card({icon, title, children, className = ''}: {icon: IconName, title: string, children: ReactNode, className?: string}) {
  return (
    <section className={`rounded-3xl bg-surface/80 ring-1 ring-white/5 px-6 py-5 min-w-0 ${className}`}>
      <h2 className="flex items-center gap-2 text-xs uppercase tracking-wider text-muted">
        <Icon name={icon} size={14} className="text-purple"/>
        {title}
      </h2>
      {children}
    </section>
  )
}

/** Settings section: low-space alerts, menu bar item, language and automatic cleanup. */
export function SettingsPanel(p: SettingsPanelProps) {
  const {t} = useI18n()
  const s = p.settings
  return (
    <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin pl-1 pr-6 pb-6 pt-1">
      <header className="px-1 mb-4">
        <h1 className="text-2xl font-semibold tracking-tight">{t('nav.settings')}</h1>
        <p className="text-sm text-muted mt-1">{t('settings.subtitle')}</p>
      </header>
      <div className="grid gap-4 grid-cols-[minmax(0,1fr)_minmax(0,1fr)] items-start">
        <Card icon="alert" title={t('settings.alertsTitle')}>
          <div className="divide-y divide-white/5">
            <SettingRow title={t('settings.alertsEnabled')} hint={t('settings.alertsEnabledHint')}
                        control={<Switch checked={s.alertsEnabled} label={t('settings.alertsEnabled')}
                                         onChange={() => p.onChange('alertsEnabled', !s.alertsEnabled)}/>}/>
            <div className="py-4">
              <div className="flex items-end justify-between gap-3">
                <div>
                  <div className="text-sm font-medium">{t('settings.threshold')}</div>
                  {p.freeNow && (
                    <div className={`text-xs mt-0.5 ${p.belowThreshold ? 'text-pink' : 'text-muted'}`}>
                      {t('settings.currentFree', {free: p.freeNow})}
                      {p.belowThreshold && ` · ${t('settings.belowNow')}`}
                    </div>
                  )}
                </div>
                <label className="flex items-baseline gap-1.5">
                  <input type="number" inputMode="numeric" min={THRESHOLD_MIN} max={THRESHOLD_MAX} step={1}
                         value={s.thresholdGB} aria-label={t('settings.thresholdInput')}
                         onChange={e => p.onChange('thresholdGB', clampThreshold(e.target.value, s.thresholdGB))}
                         className="no-drag w-16 h-9 rounded-xl bg-white/[0.06] ring-1 ring-white/10 px-2 text-right
                                    text-xl font-semibold tabular-nums outline-none focus:ring-purple/60"/>
                  <span className="text-sm text-muted">{t('settings.thresholdUnit')}</span>
                </label>
              </div>
              <div className="mt-4">
                <Slider value={s.thresholdGB} label={t('settings.threshold')}
                        onChange={v => p.onChange('thresholdGB', v)}/>
                <div className="flex justify-between text-[11px] text-muted mt-1.5 tabular-nums">
                  <span>{THRESHOLD_MIN} {t('settings.thresholdUnit')}</span>
                  <span>{THRESHOLD_MAX} {t('settings.thresholdUnit')}</span>
                </div>
              </div>
              <p className="text-xs text-muted mt-3 leading-snug">{t('settings.thresholdHint', {margin: p.rearmMargin})}</p>
            </div>
            <div className="pt-4">
              <div className="text-[11px] uppercase tracking-wider text-muted mb-2">{t('settings.preview')}</div>
              <AlertPreview title={p.preview.title} body={p.preview.body} dimmed={!s.alertsEnabled}/>
              <div className="flex flex-wrap gap-2 mt-4">
                <Button variant="secondary" size="sm" icon="sparkles" disabled={p.testing}
                        onClick={p.onTestAlert}>
                  {t('settings.testAlert')}
                </Button>
                <Button variant="ghost" size="sm" onClick={p.onOpenNotificationSettings}>
                  {t('settings.openNotificationSettings')}
                </Button>
              </div>
              <p className="text-xs text-muted mt-2 leading-snug">{t('settings.notificationsHint')}</p>
            </div>
          </div>
        </Card>
        <div className="flex flex-col gap-4 min-w-0">
        <Card icon="apps" title={t('settings.menuBarTitle')}>
          <div className="divide-y divide-white/5">
            <SettingRow title={t('settings.showInMenuBar')} hint={t('settings.showInMenuBarHint')}
                        control={<Switch checked={s.showInMenuBar} label={t('settings.showInMenuBar')}
                                         onChange={() => p.onChange('showInMenuBar', !s.showInMenuBar)}/>}/>
            <SettingRow title={t('settings.keepInMenuBar')} hint={t('settings.keepInMenuBarHint')}
                        control={<Switch checked={s.keepInMenuBar} label={t('settings.keepInMenuBar')}
                                         onChange={() => p.onChange('keepInMenuBar', !s.keepInMenuBar)}/>}/>
            <SettingRow title={t('settings.openAtLogin')} hint={t('settings.openAtLoginHint')}
                        control={<Switch checked={s.openAtLogin} label={t('settings.openAtLogin')}
                                         onChange={() => p.onChange('openAtLogin', !s.openAtLogin)}/>}/>
          </div>
          <p className="text-xs text-muted mt-2 leading-snug">{t('settings.quitHint')}</p>
        </Card>
        <Card icon="globe" title={t('settings.languageTitle')}>
          <SettingRow title={t('app.language')} hint={t('settings.languageHint')}
                      control={
                        <label className="no-drag relative flex items-center h-9 pl-3 pr-8 rounded-xl bg-white/[0.06]
                                          ring-1 ring-white/10 text-sm">
                          <select aria-label={t('app.language')} value={p.language}
                                  onChange={e => p.onLanguage(e.target.value)}
                                  className="appearance-none bg-transparent outline-none cursor-default">
                            {p.languages.map(l => <option key={l.code} value={l.code}>{l.name}</option>)}
                          </select>
                          <Icon name="chevronDown" size={12} className="absolute right-3 pointer-events-none text-muted"/>
                        </label>
                      }/>
        </Card>
        </div>
        {p.autoClean}
      </div>
    </div>
  )
}
