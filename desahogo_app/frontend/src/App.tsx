import {DashboardContainer} from './containers/DashboardContainer'
import {I18nProvider} from './i18n/I18nProvider'
import {backend} from './lib/backend'

const localizeMenus = (lang: string) => void backend.setLanguage(lang).catch(() => {})

export default function App() {
  return (
    <I18nProvider onLanguageChange={localizeMenus}>
      <DashboardContainer/>
    </I18nProvider>
  )
}
