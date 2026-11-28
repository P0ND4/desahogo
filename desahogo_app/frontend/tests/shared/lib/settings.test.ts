import {describe, expect, it} from 'vitest'
import {
  clampThreshold, DEFAULT_SETTINGS, sampleFreeBytes, sliderPercent, THRESHOLD_MAX, THRESHOLD_MIN, withSetting,
} from '../../../src/shared/lib/settings'

describe('clampThreshold', () => {
  it('keeps whole gigabytes between 1 and 100', () => {
    expect(clampThreshold(0)).toBe(THRESHOLD_MIN)
    expect(clampThreshold(-20)).toBe(1)
    expect(clampThreshold(150)).toBe(THRESHOLD_MAX)
    expect(clampThreshold(42)).toBe(42)
    expect(clampThreshold(12.6)).toBe(13)
  })
  it('parses typed text and falls back when it is not a number', () => {
    expect(clampThreshold('25')).toBe(25)
    expect(clampThreshold(' 7 ')).toBe(7)
    expect(clampThreshold('abc', 15)).toBe(15)
    expect(clampThreshold('')).toBe(DEFAULT_SETTINGS.thresholdGB)
  })
})

describe('sliderPercent', () => {
  it('maps the threshold range to 0–100 %', () => {
    expect(sliderPercent(1)).toBe(0)
    expect(sliderPercent(100)).toBe(100)
    expect(sliderPercent(50.5)).toBeCloseTo(50)
    expect(sliderPercent(500)).toBe(100)
  })
})

describe('sampleFreeBytes', () => {
  it('is just below the threshold so the preview reads as an alert', () => {
    expect(sampleFreeBytes(10)).toBe(9_400_000_000)
    for (const gb of [1, 10, 100]) expect(sampleFreeBytes(gb)).toBeLessThan(gb * 1e9)
  })
})

describe('withSetting', () => {
  it('changes one field and clamps the threshold', () => {
    expect(withSetting(DEFAULT_SETTINGS, 'alertsEnabled', false)).toEqual({...DEFAULT_SETTINGS, alertsEnabled: false})
    expect(withSetting(DEFAULT_SETTINGS, 'thresholdGB', 400).thresholdGB).toBe(100)
  })
})

describe('DEFAULT_SETTINGS', () => {
  it('matches the backend defaults', () => {
    expect(DEFAULT_SETTINGS).toEqual({thresholdGB: 10, alertsEnabled: true, showInMenuBar: true, keepInMenuBar: true,
      openAtLogin: false,
      autoClean: {enabled: false, frequency: 'weekly', weekday: 0, day: 1, hour: 10, minute: 0,
        sources: ['user_caches', 'user_logs', 'xcode_derived', 'simulator_cache']}})
  })
})
