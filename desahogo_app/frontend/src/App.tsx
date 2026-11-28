import {AppContainer} from './app/containers/AppContainer'
import {ScanProvider} from './app/providers/ScanContext'
import {DuplicatesProvider} from './app/providers/DuplicatesContext'
import {I18nProvider} from './i18n/providers/I18nProvider'
import {backend} from './shared/lib/backend'

const localizeMenus = (lang: string) => void backend.setLanguage(lang).catch(() => {})

export default function App() {
  return (
    <I18nProvider onLanguageChange={localizeMenus}>
      <ScanProvider>
        <DuplicatesProvider>
          <AppContainer/>
        </DuplicatesProvider>
      </ScanProvider>
    </I18nProvider>
  )
}
