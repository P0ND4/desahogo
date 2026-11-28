import {describe, expect, it} from 'vitest'
import {detectLanguage, translate, SUPPORTED_LANGUAGES} from '../../src/i18n/i18n'
import {en} from '../../src/i18n/messages/en'
import {es} from '../../src/i18n/messages/es'

describe('detectLanguage', () => {
  it('prefers the saved choice', () => {
    expect(detectLanguage('es', ['en-US'])).toBe('es')
  })
  it('ignores an unsupported saved value and falls back to the system languages', () => {
    expect(detectLanguage('klingon', ['es-VE', 'en-US'])).toBe('es')
  })
  it('matches the first supported system language by its base code', () => {
    expect(detectLanguage(null, ['pl-PL', 'es-419', 'en'])).toBe('es')
    expect(detectLanguage(null, ['en-GB'])).toBe('en')
  })
  it('defaults to English', () => {
    expect(detectLanguage(null, ['ar-SA'])).toBe('en')
    expect(detectLanguage(null, [])).toBe('en')
  })
  it('matches the new languages by their base code', () => {
    expect(detectLanguage(null, ['ja-JP'])).toBe('ja')
    expect(detectLanguage(null, ['fr-CA'])).toBe('fr')
    expect(detectLanguage(null, ['de-AT'])).toBe('de')
    expect(detectLanguage(null, ['it'])).toBe('it')
    expect(detectLanguage(null, ['nl-BE'])).toBe('nl')
    expect(detectLanguage(null, ['ko-KR'])).toBe('ko')
    expect(detectLanguage(null, ['ru-RU'])).toBe('ru')
    expect(detectLanguage(null, ['tr-TR'])).toBe('tr')
  })
  it('maps every Portuguese variant to Brazilian Portuguese', () => {
    for (const tag of ['pt', 'pt-BR', 'pt-PT', 'PT-br']) expect(detectLanguage(null, [tag]), tag).toBe('pt-BR')
  })
  it('maps Simplified Chinese tags to zh-Hans', () => {
    for (const tag of ['zh', 'zh-Hans', 'zh-CN', 'zh-SG', 'zh-Hans-CN', 'zh-hans-hk']) {
      expect(detectLanguage(null, [tag]), tag).toBe('zh-Hans')
    }
  })
  it('does not offer Simplified Chinese to Traditional Chinese systems', () => {
    for (const tag of ['zh-Hant', 'zh-TW', 'zh-HK', 'zh-MO', 'zh-Hant-TW']) {
      expect(detectLanguage(null, [tag]), tag).toBe('en')
    }
    expect(detectLanguage(null, ['zh-TW', 'es-ES'])).toBe('es')
  })
  it('keeps a saved region-tagged language', () => {
    expect(detectLanguage('pt-BR', ['en-US'])).toBe('pt-BR')
    expect(detectLanguage('zh-Hans', ['en-US'])).toBe('zh-Hans')
  })
})

describe('supported languages', () => {
  it('lists the twelve languages in switcher order with native names', () => {
    expect(SUPPORTED_LANGUAGES.map(l => `${l.code}:${l.name}`)).toEqual([
      'en:English', 'es:Español', 'pt-BR:Português (Brasil)', 'fr:Français', 'de:Deutsch', 'it:Italiano',
      'nl:Nederlands', 'ja:日本語', 'zh-Hans:简体中文', 'ko:한국어', 'ru:Русский', 'tr:Türkçe',
    ])
  })
  it('every code is a valid locale for number and date formatting', () => {
    for (const {code} of SUPPORTED_LANGUAGES) {
      expect(Intl.getCanonicalLocales(code)[0], code).toBe(code)
      expect(() => new Intl.DateTimeFormat(code, {dateStyle: 'medium'}).format(0), code).not.toThrow()
    }
  })
})

describe('translate', () => {
  it('returns the message in the requested language', () => {
    expect(translate('es', 'scan.button')).toBe(es.scan.button)
    expect(translate('en', 'scan.button')).toBe(en.scan.button)
  })
  it('interpolates parameters', () => {
    expect(translate('en', 'clean.movedItems', {count: '265'})).toBe('265 items')
    expect(translate('es', 'clean.movedItems', {count: '265'})).toBe('265 elementos')
  })
  it('translates the new languages', () => {
    expect(translate('de', 'nav.settings')).toBe('Einstellungen')
    expect(translate('ja', 'clean.emptyTrash')).toBe('ゴミ箱を空にする')
    expect(translate('zh-Hans', 'results.showInFinder')).toBe('在访达中显示')
  })
  it('returns the key when it does not exist, so gaps are visible', () => {
    expect(translate('es', 'nope.missing')).toBe('nope.missing')
  })
})

describe('message catalogs', () => {
  const keys = (obj: object, prefix = ''): string[] =>
    Object.entries(obj).flatMap(([k, v]) => (typeof v === 'object' ? keys(v, `${prefix}${k}.`) : [`${prefix}${k}`]))

  it('every supported language has exactly the English keys', () => {
    const reference = keys(en).sort()
    for (const lang of SUPPORTED_LANGUAGES) {
      expect(keys(lang.messages).sort(), lang.code).toEqual(reference)
    }
  })
  it('every translation keeps the placeholders of the English text', () => {
    const placeholders = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort()
    for (const lang of SUPPORTED_LANGUAGES) {
      for (const k of keys(en)) {
        expect(placeholders(translate(lang.code, k)), `${lang.code}:${k}`).toEqual(placeholders(translate('en', k)))
      }
    }
  })
  it('no translation is empty', () => {
    for (const lang of SUPPORTED_LANGUAGES) {
      for (const k of keys(lang.messages)) {
        expect(translate(lang.code, k).trim(), `${lang.code}:${k}`).not.toBe('')
      }
    }
  })
  it('every backend category and quick clean target has a translation', () => {
    const categories = ['apps', 'system', 'app_data', 'caches', 'logs', 'developer', 'trash', 'downloads', 'backups',
      'photos', 'videos', 'audio', 'documents', 'archives', 'other']
    const targets = ['user_caches', 'user_logs', 'xcode_derived', 'simulator_cache', 'npm_cache', 'gradle_cache']
    for (const id of categories) expect(Object.keys(en.categories)).toContain(id)
    for (const id of targets) expect(Object.keys(en.targets)).toContain(id)
  })
})
