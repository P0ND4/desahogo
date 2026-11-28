// Fictitious automatic cleanup state for the browser demo: weekly Sunday runs with a short history.
import type {AutoCleanRun, AutoCleanSettings, AutoCleanSource, AutoCleanStatus} from './types'

const DAY = 86_400_000
const GB = 1e9

/** Same safe list as the backend (domain.AutoCleanSources). */
export const demoAutoCleanSources: AutoCleanSource[] = [
  {id: 'user_caches', kind: 'quick_clean', default: true},
  {id: 'user_logs', kind: 'quick_clean', default: true},
  {id: 'xcode_derived', kind: 'quick_clean', default: true},
  {id: 'simulator_cache', kind: 'quick_clean', default: true},
  {id: 'npm_cache', kind: 'quick_clean', default: false},
  {id: 'gradle_cache', kind: 'quick_clean', default: false},
  {id: 'package_caches', kind: 'recommendation', default: false},
  {id: 'app_caches', kind: 'recommendation', default: false},
  {id: 'xcode_device_support', kind: 'recommendation', default: false},
  {id: 'forgotten_projects', kind: 'recommendation', default: false},
]

/** The demo has the automatic cleanup turned on, so the card shows its schedule and history. */
export const demoAutoCleanSettings: AutoCleanSettings = {
  enabled: true, frequency: 'weekly', weekday: 0, day: 1, hour: 10, minute: 0,
  sources: ['user_caches', 'user_logs', 'xcode_derived', 'simulator_cache', 'npm_cache'],
}

/** The next weekday/time after now, in local time. */
function nextLocal(now: number, weekday: number, hour: number, minute: number): number {
  const d = new Date(now)
  d.setHours(hour, minute, 0, 0)
  d.setDate(d.getDate() + ((weekday - d.getDay() + 7) % 7))
  if (d.getTime() <= now) d.setDate(d.getDate() + 7)
  return d.getTime()
}

function run(atMs: number, trigger: AutoCleanRun['trigger'], gb: number, items: number, failures: number): AutoCleanRun {
  const freedBytes = Math.round(gb * GB)
  return {
    atMs, trigger, freedBytes, items, failures,
    sources: [
      {id: 'user_caches', freedBytes: Math.round(freedBytes * 0.55), items: Math.round(items * 0.6), failures, skipped: ''},
      {id: 'xcode_derived', freedBytes: Math.round(freedBytes * 0.35), items: Math.round(items * 0.1), failures: 0, skipped: ''},
      {id: 'user_logs', freedBytes: Math.round(freedBytes * 0.1), items: Math.round(items * 0.3), failures: 0, skipped: ''},
    ],
  }
}

export function demoAutoCleanStatus(settings: AutoCleanSettings, extra: AutoCleanRun[], now = Date.now()): AutoCleanStatus {
  const last = nextLocal(now, 0, 10, 0) - 7 * DAY
  const runs = [
    ...extra,
    run(last, 'scheduled', 3.2, 1840, 2),
    run(last - 7 * DAY, 'scheduled', 2.1, 1312, 0),
    run(last - 10 * DAY + 3 * 3_600_000, 'manual', 5.8, 2905, 1),
    run(last - 14 * DAY, 'scheduled', 1.4, 960, 0),
  ]
  return {
    enabled: settings.enabled, running: false,
    nextRunMs: settings.enabled ? nextLocal(now, settings.weekday, settings.hour, settings.minute) : 0,
    lastRunMs: runs[0].atMs, runs, sources: demoAutoCleanSources,
  }
}

export function demoAutoCleanRun(now = Date.now()): AutoCleanRun {
  return run(now, 'manual', 0.8, 412, 0)
}
