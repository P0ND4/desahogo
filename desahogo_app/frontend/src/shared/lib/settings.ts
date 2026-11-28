// Pure helpers of the Settings section. No React here.
import type {AutoCleanSettings, Settings} from './types'

export const THRESHOLD_MIN = 1
export const THRESHOLD_MAX = 100
const BYTES_PER_GB = 1e9

/** Same defaults as the backend (domain.DefaultAutoCleanSettings). */
export const DEFAULT_AUTO_CLEAN: Readonly<AutoCleanSettings> = {
  enabled: false, frequency: 'weekly', weekday: 0, day: 1, hour: 10, minute: 0,
  sources: ['user_caches', 'user_logs', 'xcode_derived', 'simulator_cache'],
}

/** Same defaults as the backend (domain.DefaultSettings). */
export const DEFAULT_SETTINGS: Readonly<Settings> = {
  thresholdGB: 10, alertsEnabled: true, showInMenuBar: true, keepInMenuBar: true, openAtLogin: false,
  autoClean: {...DEFAULT_AUTO_CLEAN, sources: [...DEFAULT_AUTO_CLEAN.sources]},
}

/** Whole gigabytes between 1 and 100; text that is not a number yields the fallback. */
export function clampThreshold(value: number | string, fallback = DEFAULT_SETTINGS.thresholdGB): number {
  const n = typeof value === 'number' ? value : value.trim() === '' ? NaN : Number(value)
  if (!Number.isFinite(n)) return fallback
  return Math.min(THRESHOLD_MAX, Math.max(THRESHOLD_MIN, Math.round(n)))
}

/** Position of a threshold along the slider, 0–100 %. */
export function sliderPercent(gb: number): number {
  const clamped = Math.min(THRESHOLD_MAX, Math.max(THRESHOLD_MIN, gb))
  return ((clamped - THRESHOLD_MIN) / (THRESHOLD_MAX - THRESHOLD_MIN)) * 100
}

/** Free space used in the alert preview: a little below the threshold. */
export function sampleFreeBytes(gb: number): number {
  return Math.round(gb * 0.94 * 10) / 10 * BYTES_PER_GB
}

/** Settings with one field changed; the threshold is always clamped. */
export function withSetting<K extends keyof Settings>(s: Settings, key: K, value: Settings[K]): Settings {
  const next = {...s, [key]: value}
  return {...next, thresholdGB: clampThreshold(next.thresholdGB)}
}
