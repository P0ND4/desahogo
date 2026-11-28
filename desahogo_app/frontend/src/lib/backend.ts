// Single adapter between the UI and the Go backend (Wails bindings + events).
// Outside Wails (plain browser) it falls back to a demo backend with fictitious data.
import * as App from '../../wailsjs/go/desktop/App'
import {EventsOn, WindowToggleMaximise} from '../../wailsjs/runtime/runtime'
import type {
  CleanPreview, CleanResult, Overview, RecommendationResult, RecommendationsReport, ScanProgress, ScanResult,
} from './types'
import {parseSection, type SectionId} from './navigation'
import {
  demoCleanResult, demoOverview, demoPreview, demoProgress, demoRecommendationBytes, demoRecommendations, demoResult,
  demoScanStartedAgoMs,
} from './demo'

export interface Backend {
  getOverview(): Promise<Overview>
  startScan(): Promise<void>
  cancelScan(): Promise<void>
  previewQuickClean(): Promise<CleanPreview>
  runQuickClean(ids: string[]): Promise<CleanResult>
  moveToTrash(path: string): Promise<void>
  emptyTrash(): Promise<void>
  revealInFinder(path: string): Promise<void>
  openFullDiskAccessSettings(): Promise<void>
  /** Read-only analysis of what each recommendation would free. */
  getRecommendations(): Promise<RecommendationsReport>
  /** Runs a recommendation by ID; paths selects items of a Trash recommendation. */
  applyRecommendation(id: string, paths: string[]): Promise<RecommendationResult>
  /** Localizes native menus. */
  setLanguage(lang: string): Promise<void>
  toggleMaximise(): void
  onScanProgress(cb: (p: ScanProgress) => void): () => void
  onScanDone(cb: (r: ScanResult) => void): () => void
  onScanError(cb: (message: string) => void): () => void
}

const wailsBackend: Backend = {
  getOverview: () => App.GetOverview(),
  startScan: () => App.StartScan(),
  cancelScan: () => App.CancelScan(),
  previewQuickClean: () => App.PreviewQuickClean(),
  runQuickClean: ids => App.RunQuickClean(ids),
  moveToTrash: path => App.MoveToTrash(path),
  emptyTrash: () => App.EmptyTrash(),
  revealInFinder: path => App.RevealInFinder(path),
  openFullDiskAccessSettings: () => App.OpenFullDiskAccessSettings(),
  getRecommendations: () => App.GetRecommendations(),
  applyRecommendation: (id, paths) => App.ApplyRecommendation(id, paths),
  setLanguage: lang => App.SetLanguage(lang),
  toggleMaximise: () => WindowToggleMaximise(),
  onScanProgress: cb => EventsOn('scan:progress', cb),
  onScanDone: cb => EventsOn('scan:done', cb),
  onScanError: cb => EventsOn('scan:error', cb),
}

/** Demo scene selected with `?demo=idle|scanning|done|clean|cleaned` (plus optional `&section=<id>`) in a browser. */
export type DemoScene = 'idle' | 'scanning' | 'done' | 'clean' | 'cleaned'

function createDemoBackend(): Backend {
  const listeners = {progress: new Set<(p: ScanProgress) => void>(), done: new Set<(r: ScanResult) => void>()}
  const wait = (ms: number) => new Promise(r => setTimeout(r, ms))
  const applied = new Set<string>()
  return {
    getOverview: async () => demoOverview,
    startScan: async () => {
      setTimeout(() => listeners.progress.forEach(cb => cb(demoProgress)), 300)
      setTimeout(() => listeners.done.forEach(cb => cb(demoResult)), 2200)
    },
    cancelScan: async () => {},
    previewQuickClean: async () => (await wait(400), demoPreview),
    runQuickClean: async () => (await wait(900), demoCleanResult),
    moveToTrash: async () => {},
    emptyTrash: async () => {},
    revealInFinder: async () => {},
    openFullDiskAccessSettings: async () => {},
    getRecommendations: async () => (await wait(1200), demoRecommendations(applied)),
    applyRecommendation: async (id, paths) => {
      await wait(900)
      const freedBytes = demoRecommendationBytes(id, paths)
      applied.add(id)
      return {freedBytes, items: Math.max(1, paths.length), failures: [], ran: [], usedAdmin: false}
    },
    setLanguage: async () => {},
    toggleMaximise: () => {},
    onScanProgress: cb => (listeners.progress.add(cb), () => listeners.progress.delete(cb)),
    onScanDone: cb => (listeners.done.add(cb), () => listeners.done.delete(cb)),
    onScanError: () => () => {},
  }
}

const inWails = typeof window !== 'undefined' && 'go' in window

export const backend: Backend = inWails ? wailsBackend : createDemoBackend()

export const demoScene: DemoScene | null = inWails
  ? null
  : ((new URLSearchParams(window.location.search).get('demo') as DemoScene | null) ?? 'idle')

/** Section shown first: `?section=<id>` in a browser (demo screenshots), else the overview. */
export const initialSection: SectionId = inWails
  ? parseSection(null)
  : parseSection(new URLSearchParams(window.location.search).get('section'))

/**
 * Demo-only deep links for screenshots: `&expand=<id>` opens a recommendation's details and
 * `&confirm=<id>` opens its confirmation dialog.
 */
export const demoRecommendationParams = (() => {
  if (inWails) return {expand: null, confirm: null}
  const q = new URLSearchParams(window.location.search)
  return {expand: q.get('expand'), confirm: q.get('confirm')}
})()

export const demoInitial = {
  result: demoScene === 'done' || demoScene === 'clean' || demoScene === 'cleaned' ? demoResult : null,
  cleanResult: demoScene === 'cleaned' ? demoCleanResult : null,
  progress: demoScene === 'scanning' ? demoProgress : null,
  startedAt: demoScene === 'scanning' ? Date.now() - demoScanStartedAgoMs : null,
}

export function errorMessage(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return ''
}
