import type {MouseEvent} from 'react'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import type {LanguageCode} from '../../../i18n/i18n'
import {Logo} from '../atoms/Logo'
import {Button} from '../atoms/Button'
import {LanguageSelect} from '../molecules/LanguageSelect'

interface TopBarProps {
  canRescan: boolean
  scanning: boolean
  onRescan: () => void
  onQuickClean: () => void
  onZoom: () => void
}

export function TopBar({canRescan, scanning, onRescan, onQuickClean, onZoom}: TopBarProps) {
  const {t, lang, languages, setLang} = useI18n()

  // macOS convention: double-clicking the title bar zooms the window.
  const onDoubleClick = (e: MouseEvent<HTMLElement>) => {
    if ((e.target as HTMLElement).closest('button, select, label')) return
    onZoom()
  }

  return (
    <header className="drag h-16 shrink-0 flex items-center gap-3 pl-24 pr-5" onDoubleClick={onDoubleClick}
            title={t('topBar.zoomHint')}>
      <Logo size={26}/>
      <span className="text-lg font-semibold tracking-tight gradient-text">{t('app.name')}</span>
      <div className="flex-1"/>
      <LanguageSelect value={lang} label={t('app.language')} options={languages}
                      onChange={code => setLang(code as LanguageCode)}/>
      {canRescan && (
        <Button variant="ghost" size="sm" icon="refresh" onClick={onRescan} disabled={scanning}>{t('topBar.rescan')}</Button>
      )}
      <Button variant="primary" icon="broom" onClick={onQuickClean} disabled={scanning}>{t('topBar.quickClean')}</Button>
    </header>
  )
}
