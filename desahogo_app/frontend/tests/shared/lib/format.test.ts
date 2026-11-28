import {describe, expect, it} from 'vitest'
import {formatBytes, formatCount, percentOf, shortenPath} from '../../../src/shared/lib/format'

describe('formatBytes', () => {
  it('uses decimal units like Finder', () => {
    expect(formatBytes(0)).toBe('0 B')
    expect(formatBytes(999)).toBe('999 B')
    expect(formatBytes(1_500)).toBe('1.5 KB')
    expect(formatBytes(20_440_000_000)).toBe('20.4 GB')
    expect(formatBytes(1_000_000_000_000)).toBe('1 TB')
  })
  it('shows small values with one decimal and large ones rounded', () => {
    expect(formatBytes(123_456_789)).toBe('123 MB')
    expect(formatBytes(1_234_567)).toBe('1.2 MB')
  })
})

describe('locale-aware formatting', () => {
  it('uses the decimal separator of the language', () => {
    expect(formatBytes(20_440_000_000, 'es')).toBe('20,4 GB')
    expect(formatBytes(1_500, 'es')).toBe('1,5 KB')
    expect(formatBytes(123_456_789, 'es')).toBe('123 MB')
  })
  it('uses the decimal separator of every supported language and keeps SI units', () => {
    const comma = ['es', 'pt-BR', 'fr', 'de', 'it', 'nl', 'ru', 'tr']
    const point = ['en', 'ja', 'zh-Hans', 'ko']
    for (const locale of comma) expect(formatBytes(20_440_000_000, locale), locale).toBe('20,4 GB')
    for (const locale of point) expect(formatBytes(20_440_000_000, locale), locale).toBe('20.4 GB')
  })
  it('groups thousands for the language', () => {
    expect(formatCount(2636408, 'es')).toBe('2.636.408')
  })
})

describe('formatCount', () => {
  it('groups thousands', () => {
    expect(formatCount(2636408)).toBe('2,636,408')
  })
})

describe('percentOf', () => {
  it('never divides by zero and clamps to 0..100', () => {
    expect(percentOf(5, 0)).toBe(0)
    expect(percentOf(50, 200)).toBe(25)
    expect(percentOf(300, 200)).toBe(100)
  })
})

describe('shortenPath', () => {
  it('replaces the home with ~', () => {
    expect(shortenPath('/Users/ana/Library/Caches', '/Users/ana')).toBe('~/Library/Caches')
    expect(shortenPath('/Users/anabel/x', '/Users/ana')).toBe('/Users/anabel/x')
    expect(shortenPath('/Applications/Xcode.app', '/Users/ana')).toBe('/Applications/Xcode.app')
  })
})
