import {describe, expect, it} from 'vitest'
import {filesPerSecond, scanFraction} from '../../../../src/features/overview/lib/progress'

describe('scanFraction', () => {
  it('compares scanned bytes with the used disk space', () => {
    expect(scanFraction(50, 200, false)).toBe(0.25)
  })
  it('never reports 100% before the scan is done', () => {
    expect(scanFraction(500, 200, false)).toBe(0.99)
  })
  it('reports 100% when done', () => {
    expect(scanFraction(10, 200, true)).toBe(1)
  })
  it('is indeterminate (null) without disk information', () => {
    expect(scanFraction(10, 0, false)).toBeNull()
  })
})

describe('filesPerSecond', () => {
  it('divides files by elapsed seconds', () => {
    expect(filesPerSecond(10_000, 2_000)).toBe(5_000)
  })
  it('is zero before a full second has passed', () => {
    expect(filesPerSecond(10_000, 500)).toBe(0)
  })
})
