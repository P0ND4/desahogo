const UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

/** Formats bytes with decimal (SI) units, as Finder does, in the given locale. */
export function formatBytes(bytes: number, locale = 'en'): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 B'
  let value = bytes
  let unit = 0
  while (value >= 1000 && unit < UNITS.length - 1) {
    value /= 1000
    unit++
  }
  const digits = unit === 0 || value >= 100 ? 0 : 1
  const text = new Intl.NumberFormat(locale, {maximumFractionDigits: digits, minimumFractionDigits: 0}).format(value)
  return `${text} ${UNITS[unit]}`
}

export function formatCount(n: number, locale = 'en'): string {
  return new Intl.NumberFormat(locale).format(n)
}

export function formatPercent(fraction: number, locale = 'en'): string {
  return new Intl.NumberFormat(locale, {style: 'percent', maximumFractionDigits: fraction < 0.1 ? 1 : 0}).format(fraction)
}

export function percentOf(part: number, total: number): number {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, (part / total) * 100))
}

export function shortenPath(path: string, home: string): string {
  if (home && (path === home || path.startsWith(home + '/'))) return '~' + path.slice(home.length)
  return path
}

/** Splits a duration into minutes and seconds for localized templates. */
export function durationParts(ms: number): { m: number; s: number } {
  const total = Math.round(ms / 1000)
  return {m: Math.floor(total / 60), s: total % 60}
}
