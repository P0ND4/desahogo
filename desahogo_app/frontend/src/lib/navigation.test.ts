import {describe, expect, it} from 'vitest'
import {DEFAULT_SECTION, SECTIONS, parseSection, sectionForShortcut} from './navigation'

const key = (k: string, mods: Partial<Record<'metaKey' | 'ctrlKey' | 'altKey' | 'shiftKey', boolean>> = {}) =>
  ({key: k, metaKey: false, ctrlKey: false, altKey: false, shiftKey: false, ...mods})

describe('SECTIONS', () => {
  it('lists the six sections in sidebar order', () => {
    expect(SECTIONS).toEqual(['overview', 'recommendations', 'spaceMap', 'duplicates', 'uninstaller', 'settings'])
  })
})

describe('parseSection', () => {
  it('accepts every known section id', () => {
    for (const id of SECTIONS) expect(parseSection(id)).toBe(id)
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
  it('maps Cmd+1…Cmd+6 to the sections in order', () => {
    SECTIONS.forEach((id, i) => expect(sectionForShortcut(key(String(i + 1), {metaKey: true}))).toBe(id))
  })
  it('ignores digits without Cmd, out of range or with extra modifiers', () => {
    expect(sectionForShortcut(key('1'))).toBeNull()
    expect(sectionForShortcut(key('7', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('0', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('a', {metaKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {metaKey: true, shiftKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {metaKey: true, altKey: true}))).toBeNull()
    expect(sectionForShortcut(key('1', {ctrlKey: true}))).toBeNull()
  })
})
