// Pure i18n core: language catalog, detection and translation. No React here.
import {en, type Messages} from './messages/en'
import {es} from './messages/es'

export type LanguageCode = 'en' | 'es'

export interface Language {
  code: LanguageCode
  /** Name of the language in that language, for the selector. */
  name: string
  messages: Messages
}

/** To add a language: create messages/<code>.ts typed as Messages and list it here. */
export const SUPPORTED_LANGUAGES: Language[] = [
  {code: 'en', name: 'English', messages: en},
  {code: 'es', name: 'Español', messages: es},
]

export const DEFAULT_LANGUAGE: LanguageCode = 'en'

export type Params = Record<string, string | number>

function isSupported(code: string | null | undefined): code is LanguageCode {
  return !!code && SUPPORTED_LANGUAGES.some(l => l.code === code)
}

/** Picks the saved language, else the first supported system language, else English. */
export function detectLanguage(saved: string | null, systemLanguages: readonly string[]): LanguageCode {
  if (isSupported(saved)) return saved
  for (const tag of systemLanguages) {
    const base = tag.toLowerCase().split('-')[0]
    if (isSupported(base)) return base
  }
  return DEFAULT_LANGUAGE
}

function lookup(messages: Messages, key: string): string | undefined {
  let node: unknown = messages
  for (const part of key.split('.')) {
    if (node && typeof node === 'object' && part in node) node = (node as Record<string, unknown>)[part]
    else return undefined
  }
  return typeof node === 'string' ? node : undefined
}

/** Translates a dotted key, falling back to English and then to the key itself. */
export function translate(lang: LanguageCode, key: string, params?: Params): string {
  const messages = SUPPORTED_LANGUAGES.find(l => l.code === lang)?.messages ?? en
  const template = lookup(messages, key) ?? lookup(en, key) ?? key
  if (!params) return template
  return template.replace(/\{(\w+)\}/g, (match, name: string) => (name in params ? String(params[name]) : match))
}
