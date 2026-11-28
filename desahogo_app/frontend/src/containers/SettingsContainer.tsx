import {useCallback} from 'react'
import type {Overview} from '../lib/types'
import type {LanguageCode} from '../i18n/i18n'
import {formatBytes} from '../lib/format'
import {sampleFreeBytes} from '../lib/settings'
import {useI18n} from '../i18n/I18nProvider'
import {useSettings} from '../hooks/useSettings'
import {SettingsPanel} from '../components/organisms/SettingsPanel'
import type {ToastMessage} from '../components/organisms/Toast'

/** Free space must climb this far above the threshold before a new alert (domain.RearmMarginBytes). */
const REARM_MARGIN_BYTES = 2e9

interface SettingsContainerProps {
  overview: Overview | null
  notify: (kind: ToastMessage['kind'], text: string) => void
}

/** Settings section: menu bar item, low-space alerts and language. */
export function SettingsContainer({overview, notify}: SettingsContainerProps) {
  const {t, lang, locale, languages, setLang} = useI18n()
  const onSaveError = useCallback((message: string) => {
    notify('error', message ? `${t('settings.saveError')} · ${message}` : t('settings.saveError'))
  }, [notify, t])
  const s = useSettings(onSaveError)

  const testAlert = useCallback(async () => {
    const ok = await s.testAlert()
    notify(ok ? 'success' : 'error', ok ? t('settings.testSent') : t('settings.testFailed'))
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
    />
  )
}
