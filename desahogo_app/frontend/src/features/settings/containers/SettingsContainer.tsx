import {backend} from '../../../shared/lib/backend'
import {useCallback} from 'react'
import type {Overview} from '../../../shared/lib/types'
import type {LanguageCode} from '../../../i18n/i18n'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {sampleFreeBytes} from '../../../shared/lib/settings'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useSettings} from '../hooks/useSettings'
import {useAutoClean} from '../hooks/useAutoClean'
import {withAutoClean} from '../lib/autoclean'
import {errorMessage} from '../../../shared/lib/backend'
import type {AutoCleanSettings} from '../../../shared/lib/types'
import {SettingsPanel} from '../components/SettingsPanel'
import {AutoCleanCard} from '../components/AutoCleanCard'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

/** Free space must climb this far above the threshold before a new alert (domain.RearmMarginBytes). */
const REARM_MARGIN_BYTES = 2e9

interface SettingsContainerProps {
  overview: Overview | null
  notify: (kind: ToastMessage['kind'], text: string) => void
}

/** Settings section: menu bar item, low-space alerts, language and automatic cleanup. */
export function SettingsContainer({overview, notify}: SettingsContainerProps) {
  const {t, lang, locale, languages, setLang} = useI18n()
  const onSaveError = useCallback((message: string) => {
    notify('error', message ? `${t('settings.saveError')} · ${message}` : t('settings.saveError'))
  }, [notify, t])
  const s = useSettings(onSaveError)
  const ac = s.settings?.autoClean
  const auto = useAutoClean(ac ? [ac.enabled, ac.frequency, ac.weekday, ac.day, ac.hour, ac.minute].join() : '')
  const {change} = s
  const changeAutoClean = useCallback((patch: Partial<AutoCleanSettings>) => {
    if (ac) change('autoClean', withAutoClean(ac, patch))
  }, [ac, change])
  const runNow = useCallback(async () => {
    try {
      const r = await auto.runNow()
      notify('success', r.freedBytes > 0
        ? t('autoClean.ran', {freed: formatBytes(r.freedBytes, locale), count: formatCount(r.items, locale)})
        : t('autoClean.ranNothing'))
    } catch (e) {
      const message = errorMessage(e)
      notify('error', message ? `${t('autoClean.runError')} · ${message}` : t('autoClean.runError'))
    }
  }, [auto, notify, t, locale])

  const testAlert = useCallback(async () => {
    const error = await s.testAlert()
    if (error === null) notify('success', t('settings.testSent'))
    else notify('error', /not allowed/i.test(error) ? t('settings.testNotAllowed') : t('settings.testFailed'))
  }, [s, notify, t])

  if (s.status === 'error') {
    return <p className="text-sm text-pink px-2 py-6">{t('settings.loadError')}</p>
  }
  if (!s.settings) {
    return <div className="flex-1 m-1 mr-6 mb-6 rounded-3xl bg-white/[0.04] animate-pulse"/>
  }

  const gb = s.settings.thresholdGB
  const free = overview?.diskFree ?? null
  return (
    <SettingsPanel
      settings={s.settings}
      freeNow={free === null ? null : formatBytes(free, locale)}
      belowThreshold={free !== null && free < gb * 1e9}
      rearmMargin={formatBytes(REARM_MARGIN_BYTES, locale)}
      preview={{
        title: t('settings.alertTitle'),
        body: t('settings.alertBody', {free: formatBytes(sampleFreeBytes(gb), locale)}),
      }}
      testing={s.testing}
      language={lang}
      languages={languages}
      onChange={s.change}
      onLanguage={code => setLang(code as LanguageCode)}
      onTestAlert={() => void testAlert()}
      onOpenNotificationSettings={() => void backend.openNotificationSettings().catch(() => {})}
      autoClean={
        <AutoCleanCard settings={s.settings.autoClean} status={auto.status} running={auto.running}
                       onChange={changeAutoClean} onRunNow={() => void runNow()}/>
      }
    />
  )
}
