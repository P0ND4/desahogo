import {AppContainer} from './containers/AppContainer'
import {ScanProvider} from './hooks/ScanContext'
import {I18nProvider} from './i18n/I18nProvider'
import {backend} from './lib/backend'

const localizeMenus = (lang: string) => void backend.setLanguage(lang).catch(() => {})

export default function App() {
  return (
    <I18nProvider onLanguageChange={localizeMenus}>
      <ScanProvider>
        <AppContainer/>
      </ScanProvider>
    </I18nProvider>
  )
}
