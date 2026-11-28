import {describe, expect, it} from 'vitest'
import {DEFAULT_SECTION, SECTIONS, parseSection, sectionForShortcut} from '../../../src/shared/lib/navigation'

const key = (k: string, mods: Partial<Record<'metaKey' | 'ctrlKey' | 'altKey' | 'shiftKey', boolean>> = {}) =>
  ({key: k, metaKey: false, ctrlKey: false, altKey: false, shiftKey: false, ...mods})

describe('SECTIONS', () => {
  it('lists the seven sections in sidebar order, History right after the space map', () => {
    expect(SECTIONS).toEqual(['overview', 'recommendations', 'spaceMap', 'history', 'duplicates', 'uninstaller', 'settings'])
  })
})

describe('parseSection', () => {
  it('accepts every known section id', () => {
    for (const id of SECTIONS) expect(parseSection(id)).toBe(id)
  })
  it('opens the history with ?section=history', () => {
    expect(parseSection('history')).toBe('history')
  })
  it('accepts the short alias "map" for the space map', () => {
    expect(parseSection('map')).toBe('spaceMap')
  })
  it('defaults to overview when missing or unknown', () => {
    expect(DEFAULT_SECTION).toBe('overview')
    expect(parseSection(null)).toBe('overview')
    expect(parseSection('')).toBe('overview')
    expect(parseSection('toString')).toBe('overview')
    expect(parseSection('nope')).toBe('overview')
  })
})

describe('sectionForShortcut', () => {
  it('maps Cmd+1…Cmd+7 to the sections in order', () => {
    SECTIONS.forEach((id, i) => expect(sectionForShortcut(key(String(i + 1), {metaKey: true}))).toBe(id))
  })
  it('ignores digits without Cmd, out of range or with extra modifiers', () => {
    expect(sectionForShortcut(key('1'))).toBeNull()
    expect(sectionForShortcut(key('8', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('0', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('a', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {metaKey: true, shiftKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {metaKey: true, altKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {ctrlKey: true}))).toBeNull()
  })
})
