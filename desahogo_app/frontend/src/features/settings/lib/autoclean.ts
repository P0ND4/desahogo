// Pure helpers of the automatic cleanup settings. No React here.
import type {AutoCleanSettings, AutoCleanSource} from '../../../shared/lib/types'

type Translate = (key: string, params?: Record<string, string>) => string

/** A Sunday at noon UTC: day 0 of the weekday names. */
const SUNDAY_UTC = Date.UTC(2026, 10, 29, 12)
const DAY_MS = 86_400_000
const MAX_DAY = 28

/** The weekday name (0 is Sunday) in the UI language. */
export function weekdayName(weekday: number, locale: string): string {
  return new Intl.DateTimeFormat(locale, {weekday: 'long', timeZone: 'UTC'}).format(SUNDAY_UTC + weekday * DAY_MS)
}

/** "HH:MM" for an <input type="time">. */
export function timeInputValue(hour: number, minute: number): string {
  return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
}

/** Parses "HH:MM"; anything else is null. */
export function parseTimeInput(value: string): {hour: number, minute: number} | null {
  const m = /^(\d{1,2}):(\d{2})$/.exec(value.trim())
  if (!m) return null
  const hour = Number(m[1]), minute = Number(m[2])
  if (hour > 23 || minute > 59) return null
  return {hour, minute}
}

function clockLabel(hour: number, minute: number, locale: string): string {
  return new Intl.DateTimeFormat(locale, {hour: 'numeric', minute: '2-digit', timeZone: 'UTC'})
    .format(Date.UTC(2026, 0, 1, hour, minute))
}

/** "Every Sunday at 10:00 AM" and the like. */
export function scheduleSummary(s: AutoCleanSettings, t: Translate, locale: string): string {
  const time = clockLabel(s.hour, s.minute, locale)
  switch (s.frequency) {
    case 'daily':
      return t('autoClean.everyDay', {time})
    case 'monthly':
      return t('autoClean.everyMonth', {day: String(s.day), time})
    default:
      return t('autoClean.everyWeek', {weekday: weekdayName(s.weekday, locale), time})
  }
}

/** A run time in local time: "Sun, Nov 29, 10:00 AM". */
export function formatRunDate(ms: number, locale: string): string {
  return new Intl.DateTimeFormat(locale, {weekday: 'short', month: 'short', day: 'numeric', hour: 'numeric',
    minute: '2-digit'}).format(ms).replace(/\./g, '')
}

export function sourceIds(sources: readonly AutoCleanSource[]): string[] {
  return sources.map(s => s.id)
}

/** Selects or clears a source; the result keeps the safe list's order and only its IDs. */
export function toggleSource(selected: readonly string[], id: string, allowed: readonly AutoCleanSource[]): string[] {
  const on = new Set(selected)
  if (on.has(id)) on.delete(id)
  else on.add(id)
  return allowed.filter(s => on.has(s.id)).map(s => s.id)
}

const clamp = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, Math.round(n)))

/** The settings with a change applied and the schedule clamped as the backend does. */
export function withAutoClean(s: AutoCleanSettings, patch: Partial<AutoCleanSettings>): AutoCleanSettings {
  const next = {...s, ...patch}
  return {
    ...next,
    weekday: clamp(next.weekday, 0, 6), day: clamp(next.day, 1, MAX_DAY),
    hour: clamp(next.hour, 0, 23), minute: clamp(next.minute, 0, 59),
  }
}
