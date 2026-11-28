import {createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode} from 'react'
import {detectLanguage, SUPPORTED_LANGUAGES, translate, type LanguageCode, type Params} from '../i18n'
import type {Category} from '../../shared/lib/types'

const STORAGE_KEY = 'desahogo.language'

interface I18nValue {
  lang: LanguageCode
  /** BCP 47 tag used for number formatting. */
  locale: string
  languages: typeof SUPPORTED_LANGUAGES
  setLang: (lang: LanguageCode) => void
  t: (key: string, params?: Params) => string
  /** Translated category name, falling back to the backend name. */
  categoryName: (c: Pick<Category, 'id' | 'name'>) => string
  categoryDescription: (c: Pick<Category, 'id' | 'description'>) => string
}

const I18nContext = createContext<I18nValue | null>(null)

function readSaved(): string | null {
  try {
    return localStorage.getItem(STORAGE_KEY)
  } catch {
    return null
  }
}

interface I18nProviderProps {
  children: ReactNode
  /** Called whenever the language is set, e.g. to localize native menus. */
  onLanguageChange?: (lang: LanguageCode) => void
}

export function I18nProvider({children, onLanguageChange}: I18nProviderProps) {
  const [lang, setLangState] = useState<LanguageCode>(() => detectLanguage(readSaved(), navigator.languages ?? []))

  useEffect(() => {
    document.documentElement.lang = lang
    onLanguageChange?.(lang)
  }, [lang, onLanguageChange])

  const setLang = useCallback((next: LanguageCode) => {
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      // storage unavailable: the choice lasts for this session only
    }
    setLangState(next)
  }, [])

  const value = useMemo<I18nValue>(() => {
    const t = (key: string, params?: Params) => translate(lang, key, params)
    const maybe = (key: string, fallback: string) => {
      const text = t(key)
      return text === key ? fallback : text
    }
    return {
      lang,
      locale: lang,
      languages: SUPPORTED_LANGUAGES,
      setLang,
      t,
      categoryName: c => maybe(`categories.${c.id}.name`, c.name),
      categoryDescription: c => maybe(`categories.${c.id}.description`, c.description),
    }
  }, [lang, setLang])

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n(): I18nValue {
  const ctx = useContext(I18nContext)
  if (!ctx) throw new Error('useI18n must be used inside <I18nProvider>')
  return ctx
}
