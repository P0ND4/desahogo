/**
 * Fraction of the scan completed, estimated as scanned bytes over the used disk space.
 * Returns null when the used space is unknown, so the UI can show an indeterminate state.
 * Never reaches 1 before the scan is done, because the estimate can overshoot.
 */
export function scanFraction(scannedBytes: number, usedBytes: number, done: boolean): number | null {
  if (done) return 1
  if (usedBytes <= 0) return null
  return Math.min(0.99, Math.max(0, scannedBytes / usedBytes))
}

/** Files scanned per second, rounded. Zero until a full second has passed. */
export function filesPerSecond(files: number, elapsedMs: number): number {
  if (elapsedMs < 1000) return 0
  return Math.round(files / (elapsedMs / 1000))
}
