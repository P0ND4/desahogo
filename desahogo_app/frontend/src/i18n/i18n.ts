// Pure i18n core: language catalog, detection and translation. No React here.
import {en, type Messages} from './messages/en'
import {es} from './messages/es'
import {ptBR} from './messages/pt-BR'
import {fr} from './messages/fr'
import {de} from './messages/de'
import {it} from './messages/it'
import {nl} from './messages/nl'
import {ja} from './messages/ja'
import {zhHans} from './messages/zh-Hans'
import {ko} from './messages/ko'
import {ru} from './messages/ru'
import {tr} from './messages/tr'

/** BCP 47 tags, also used as the Intl locale for numbers and dates. */
export type LanguageCode = 'en' | 'es' | 'pt-BR' | 'fr' | 'de' | 'it' | 'nl' | 'ja' | 'zh-Hans' | 'ko' | 'ru' | 'tr'

export interface Language {
  code: LanguageCode
  /** Name of the language in that language, for the selector. */
  name: string
  messages: Messages
}

/** To add a language: create messages/<code>.ts typed as Messages and list it here, in switcher order. */
export const SUPPORTED_LANGUAGES: Language[] = [
  {code: 'en', name: 'English', messages: en},
  {code: 'es', name: 'Español', messages: es},
  {code: 'pt-BR', name: 'Português (Brasil)', messages: ptBR},
  {code: 'fr', name: 'Français', messages: fr},
  {code: 'de', name: 'Deutsch', messages: de},
  {code: 'it', name: 'Italiano', messages: it},
  {code: 'nl', name: 'Nederlands', messages: nl},
  {code: 'ja', name: '日本語', messages: ja},
  {code: 'zh-Hans', name: '简体中文', messages: zhHans},
  {code: 'ko', name: '한국어', messages: ko},
  {code: 'ru', name: 'Русский', messages: ru},
  {code: 'tr', name: 'Türkçe', messages: tr},
]

export const DEFAULT_LANGUAGE: LanguageCode = 'en'

export type Params = Record<string, string | number>

function isSupported(code: string | null | undefined): code is LanguageCode {
  return !!code && SUPPORTED_LANGUAGES.some(l => l.code === code)
}

const TRADITIONAL_CHINESE_REGIONS = ['tw', 'hk', 'mo']

/** Maps a system language tag to a supported language, honouring script and region where it matters. */
function matchSystemTag(tag: string): LanguageCode | undefined {
  const parts = tag.toLowerCase().split(/[-_]/)
  const base = parts[0]
  if (base === 'pt') return 'pt-BR'
  if (base === 'zh') {
    if (parts.includes('hans')) return 'zh-Hans'
    if (parts.includes('hant') || parts.some(p => TRADITIONAL_CHINESE_REGIONS.includes(p))) return undefined
    return 'zh-Hans'
  }
  return isSupported(base) ? base : undefined
}

/** Picks the saved language, else the first supported system language, else English. */
export function detectLanguage(saved: string | null, systemLanguages: readonly string[]): LanguageCode {
  if (isSupported(saved)) return saved
  for (const tag of systemLanguages) {
    const match = matchSystemTag(tag)
    if (match) return match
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
