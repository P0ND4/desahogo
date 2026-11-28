import {describe, expect, it} from 'vitest'
import {detectLanguage, translate, SUPPORTED_LANGUAGES} from './i18n'
import {en} from './messages/en'
import {es} from './messages/es'

describe('detectLanguage', () => {
  it('prefers the saved choice', () => {
    expect(detectLanguage('es', ['en-US'])).toBe('es')
  })
  it('ignores an unsupported saved value and falls back to the system languages', () => {
    expect(detectLanguage('klingon', ['es-VE', 'en-US'])).toBe('es')
  })
  it('matches the first supported system language by its base code', () => {
    expect(detectLanguage(null, ['fr-FR', 'es-419', 'en'])).toBe('es')
    expect(detectLanguage(null, ['en-GB'])).toBe('en')
  })
  it('defaults to English', () => {
    expect(detectLanguage(null, ['ja-JP'])).toBe('en')
    expect(detectLanguage(null, [])).toBe('en')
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
