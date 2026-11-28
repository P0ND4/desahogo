import {describe, expect, it} from 'vitest'
import {
  formatRunDate, parseTimeInput, scheduleSummary, sourceIds, timeInputValue, toggleSource, weekdayName, withAutoClean,
} from '../../../../src/features/settings/lib/autoclean'
import {DEFAULT_AUTO_CLEAN} from '../../../../src/shared/lib/settings'
import type {AutoCleanSource} from '../../../../src/shared/lib/types'

const t = (key: string, params: Record<string, string> = {}) =>
  `${key}(${Object.entries(params).map(([k, v]) => `${k}=${v}`).join(',')})`

describe('weekdayName', () => {
  it('names weekdays from 0 (Sunday) in the UI language', () => {
    expect(weekdayName(0, 'en')).toBe('Sunday')
    expect(weekdayName(3, 'en')).toBe('Wednesday')
    expect(weekdayName(0, 'es')).toBe('domingo')
    expect(weekdayName(6, 'es')).toBe('sábado')
  })
})

describe('time input', () => {
  it('pads hours and minutes', () => {
    expect(timeInputValue(9, 5)).toBe('09:05')
    expect(timeInputValue(23, 59)).toBe('23:59')
  })
  it('parses valid times only', () => {
    expect(parseTimeInput('10:30')).toEqual({hour: 10, minute: 30})
    expect(parseTimeInput('00:00')).toEqual({hour: 0, minute: 0})
    expect(parseTimeInput('24:00')).toBeNull()
    expect(parseTimeInput('7:61')).toBeNull()
    expect(parseTimeInput('')).toBeNull()
  })
})

describe('scheduleSummary', () => {
  it('describes each frequency with a localized time', () => {
    const s = {...DEFAULT_AUTO_CLEAN}
    expect(scheduleSummary({...s, frequency: 'daily'}, t, 'en')).toBe('autoClean.everyDay(time=10:00 AM)')
    expect(scheduleSummary(s, t, 'en')).toBe('autoClean.everyWeek(weekday=Sunday,time=10:00 AM)')
    expect(scheduleSummary({...s, frequency: 'monthly', day: 15, hour: 18, minute: 5}, t, 'es'))
      .toBe('autoClean.everyMonth(day=15,time=18:05)')
  })
})

describe('formatRunDate', () => {
  it('shows weekday, date and time in local time', () => {
    const ms = new Date(2026, 10, 29, 10, 0).getTime()
    expect(formatRunDate(ms, 'en')).toBe('Sun, Nov 29, 10:00 AM')
    expect(formatRunDate(ms, 'es')).toBe('dom, 29 nov, 10:00')
  })
})

describe('sources', () => {
  const allowed: AutoCleanSource[] = [
    {id: 'user_caches', kind: 'quick_clean', default: true},
    {id: 'user_logs', kind: 'quick_clean', default: true},
    {id: 'app_caches', kind: 'recommendation', default: false},
  ]
  it('toggles a source keeping the safe list order and dropping unknown IDs', () => {
    expect(toggleSource(['app_caches', 'docker_prune'], 'user_caches', allowed)).toEqual(['user_caches', 'app_caches'])
    expect(toggleSource(['user_caches', 'app_caches'], 'user_caches', allowed)).toEqual(['app_caches'])
    expect(toggleSource([], 'docker_prune', allowed)).toEqual([])
  })
  it('lists ids', () => {
    expect(sourceIds(allowed)).toEqual(['user_caches', 'user_logs', 'app_caches'])
  })
})

describe('withAutoClean', () => {
  it('merges a change and clamps the schedule', () => {
    const next = withAutoClean(DEFAULT_AUTO_CLEAN, {day: 31, hour: 30, weekday: -1})
    expect(next).toEqual({...DEFAULT_AUTO_CLEAN, day: 28, hour: 23, weekday: 0})
    expect(withAutoClean(DEFAULT_AUTO_CLEAN, {enabled: true}).enabled).toBe(true)
  })
})
