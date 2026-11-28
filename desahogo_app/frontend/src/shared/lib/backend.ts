// Single adapter between the UI and the Go backend (Wails bindings + events).
// Outside Wails (plain browser) it falls back to a demo backend with fictitious data.
import * as App from '../../../wailsjs/go/desktop/App'
import {EventsOn, WindowToggleMaximise} from '../../../wailsjs/runtime/runtime'
import type {
  AutoCleanRun, AutoCleanStatus, AppDetail, CleanPreview, CleanResult, DuplicateProgress, DuplicatesReport, DuplicatesTrashResult, GrowthReport,
  ExternalVolume, HistoryOverview, InstalledApp, MoveProgress, MoveResult, Overview,
  RecommendationResult, RecommendationsReport, ScanProgress, ScanResult, Settings, SpaceFolder, UninstallResult,
} from './types'
import {parseSection, type SectionId} from './navigation'
import {DEFAULT_SETTINGS, withSetting} from './settings'
import {
  demoCleanResult, demoDuplicateProgress, demoDuplicates, demoNoDuplicates, demoOverview, demoPreview, demoProgress,
  demoRecommendationBytes, demoRecommendations, demoResult, demoScanStartedAgoMs, demoTrashDuplicates, demoAppDetail,
  demoAppSizes, demoApps, demoUninstall, demoExploreFolder, demoForgetFolder,
} from './demo'
import {demoCompare, demoHistory} from './demoHistory'
import {demoAutoCleanRun, demoAutoCleanSettings, demoAutoCleanStatus} from './demoAutoClean'
import {demoMoveProgress, demoMoveResult, demoVolumes} from './demoMove'
import {settings} from '../../../wailsjs/go/models'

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
  /** Starts the read-only duplicate scan of the home folder; results arrive as events. */
  startDuplicateScan(): Promise<void>
  cancelDuplicateScan(): Promise<void>
  /** Moves copies from the last duplicate scan to the Trash; the backend always keeps one copy. */
  trashDuplicates(paths: string[]): Promise<DuplicatesTrashResult>
  onDuplicatesProgress(cb: (p: DuplicateProgress) => void): () => void
  onDuplicatesDone(cb: (r: DuplicatesReport) => void): () => void
  onDuplicatesError(cb: (message: string) => void): () => void
  onDuplicatesCancelled(cb: () => void): () => void
  /** Lists the apps the user can remove, without sizes (fast). */
  listApps(): Promise<InstalledApp[]>
  /** Sizes of the apps from the last listApps, by path (slower). */
  measureApps(): Promise<Record<string, number>>
  /** Read-only: what an app keeps in the user's Library. */
  getAppLeftovers(appPath: string): Promise<AppDetail>
  /** Moves the app and the chosen leftovers to the Trash; the backend only accepts paths it found. */
  uninstallApp(appPath: string, leftovers: string[]): Promise<UninstallResult>
  /** Read-only: a folder of the last full scan with its largest children (from memory, not the disk). */
  exploreFolder(path: string): Promise<SpaceFolder>
  /** Recorded scans and the free space series. */
  getHistory(): Promise<HistoryOverview>
  /** What grew and shrank between two recorded scans; '' means latest (to) or the default baseline (from). */
  compareSnapshots(fromId: string, toId: string): Promise<GrowthReport>
  /** Read-only: connected drives files can be moved to. */
  listExternalVolumes(): Promise<ExternalVolume[]>
  /** Copies the items to the drive, verifies every copy, then moves each original to the Trash. Results arrive as events. */
  startMoveToVolume(paths: string[], mount: string): Promise<void>
  /** Stops the move; the item being copied is removed from the drive and its original stays. */
  cancelMove(): Promise<void>
  onMoveProgress(cb: (p: MoveProgress) => void): () => void
  onMoveDone(cb: (r: MoveResult) => void): () => void
  onMoveError(cb: (message: string) => void): () => void
  onMoveCancelled(cb: (r: MoveResult) => void): () => void
  /** Menu bar and low-space alert settings. */
  getSettings(): Promise<Settings>
  /** Saves and applies the settings; returns them as stored (threshold clamped). */
  saveSettings(s: Settings): Promise<Settings>
  /** Sends a sample low-space notification. */
  testAlert(): Promise<void>
  openNotificationSettings(): Promise<void>
  /** Next scheduled automatic cleanup, the recorded runs and the safe sources. */
  getAutoCleanStatus(): Promise<AutoCleanStatus>
  /** Runs the automatic cleanup now with the selected sources (Trash only, never permanent actions). */
  runAutoCleanNow(): Promise<AutoCleanRun>
  /** The user picked "Quick clean…" in the menu bar item. */
  onTrayQuickClean(cb: () => void): () => void
  /** The user picked "Scan now" in the menu bar item. */
  onTrayScan(cb: () => void): () => void
  /** Localizes native menus, the menu bar item and alerts. */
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
  startDuplicateScan: () => App.StartDuplicateScan(),
  cancelDuplicateScan: () => App.CancelDuplicateScan(),
  trashDuplicates: paths => App.TrashDuplicates(paths),
  onDuplicatesProgress: cb => EventsOn('duplicates:progress', cb),
  onDuplicatesDone: cb => EventsOn('duplicates:done', cb),
  onDuplicatesError: cb => EventsOn('duplicates:error', cb),
  onDuplicatesCancelled: cb => EventsOn('duplicates:cancelled', cb),
  listApps: () => App.ListApps(),
  measureApps: () => App.MeasureApps(),
  getAppLeftovers: path => App.GetAppLeftovers(path),
  uninstallApp: (path, leftovers) => App.UninstallApp(path, leftovers),
  exploreFolder: path => App.ExploreFolder(path) as Promise<SpaceFolder>,
  getHistory: () => App.GetHistory() as Promise<HistoryOverview>,
  compareSnapshots: (fromId, toId) => App.CompareSnapshots(fromId, toId) as Promise<GrowthReport>,
  listExternalVolumes: () => App.ListExternalVolumes() as Promise<ExternalVolume[]>,
  startMoveToVolume: (paths, mount) => App.StartMoveToVolume(paths, mount),
  cancelMove: () => App.CancelMove(),
  onMoveProgress: cb => EventsOn('move:progress', cb),
  onMoveDone: cb => EventsOn('move:done', cb),
  onMoveError: cb => EventsOn('move:error', cb),
  onMoveCancelled: cb => EventsOn('move:cancelled', cb),
  getSettings: () => App.GetSettings() as Promise<Settings>,
  saveSettings: s => App.SaveSettings(settings.Settings.createFrom(s)) as Promise<Settings>,
  testAlert: () => App.TestAlert(),
  openNotificationSettings: () => App.OpenNotificationSettings(),
  getAutoCleanStatus: () => App.GetAutoCleanStatus() as Promise<AutoCleanStatus>,
  runAutoCleanNow: () => App.RunAutoCleanNow() as Promise<AutoCleanRun>,
  onTrayQuickClean: cb => EventsOn('tray:quick-clean', cb),
  onTrayScan: cb => EventsOn('tray:scan', cb),
  setLanguage: lang => App.SetLanguage(lang),
  toggleMaximise: () => WindowToggleMaximise(),
  onScanProgress: cb => EventsOn('scan:progress', cb),
  onScanDone: cb => EventsOn('scan:done', cb),
  onScanError: cb => EventsOn('scan:error', cb),
}

/** Demo scene selected with `?demo=idle|scanning|done|clean|cleaned` (plus optional `&section=<id>`) in a browser. */
export type DemoScene = 'idle' | 'scanning' | 'done' | 'clean' | 'cleaned'

/** Size of a demo item shown in the Overview (a typical 1.2 GB for anything else). */
function demoItemBytes(path: string): number {
  const items = [...demoResult.report.categories.flatMap(c => c.topItems), ...demoResult.report.largestFiles]
  return items.find(i => i.path === path)?.bytes ?? 1.2e9
}

function createDemoBackend(): Backend {
  const listeners = {progress: new Set<(p: ScanProgress) => void>(), done: new Set<(r: ScanResult) => void>()}
  const wait = (ms: number) => new Promise(r => setTimeout(r, ms))
  const applied = new Set<string>()
  const dup = {
    progress: new Set<(p: DuplicateProgress) => void>(), done: new Set<(r: DuplicatesReport) => void>(),
    cancelled: new Set<() => void>(), timers: [] as ReturnType<typeof setTimeout>[], report: demoDuplicates,
  }
  const on = <T>(set: Set<T>, cb: T) => (set.add(cb), () => void set.delete(cb))
  const removedApps = new Set<string>()
  let settings: Settings = {...DEFAULT_SETTINGS, autoClean: {...demoAutoCleanSettings}}
  const autoRuns: AutoCleanRun[] = []
  const move = {
    progress: new Set<(p: MoveProgress) => void>(), done: new Set<(r: MoveResult) => void>(),
    cancelled: new Set<(r: MoveResult) => void>(), timers: [] as ReturnType<typeof setTimeout>[],
  }
  return {
    getOverview: async () => demoOverview,
    startScan: async () => {
      setTimeout(() => listeners.progress.forEach(cb => cb(demoProgress)), 300)
      setTimeout(() => listeners.done.forEach(cb => cb(demoResult)), 2200)
    },
    cancelScan: async () => {},
    previewQuickClean: async () => (await wait(400), demoPreview),
    runQuickClean: async () => (await wait(900), demoCleanResult),
    moveToTrash: async path => demoForgetFolder(path),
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
    startDuplicateScan: async () => {
      const steps: [number, DuplicateProgress][] = [
        [200, {...demoDuplicateProgress, phase: 'listing', candidates: 0, compared: 0, bytesHashed: 0, bytesToHash: 0}],
        [900, {...demoDuplicateProgress, phase: 'comparing', compared: 12, bytesHashed: 0, bytesToHash: 0}],
        [1600, demoDuplicateProgress],
      ]
      dup.timers = steps.map(([ms, p]) => setTimeout(() => dup.progress.forEach(cb => cb(p)), ms))
      dup.timers.push(setTimeout(() => {
        dup.report = demoDuplicates
        dup.done.forEach(cb => cb(demoDuplicates))
      }, 2800))
    },
    cancelDuplicateScan: async () => {
      dup.timers.forEach(clearTimeout)
      dup.cancelled.forEach(cb => cb())
    },
    trashDuplicates: async paths => {
      await wait(800)
      const res = demoTrashDuplicates(dup.report, paths)
      dup.report = res.report
      return res
    },
    onDuplicatesProgress: cb => on(dup.progress, cb),
    onDuplicatesDone: cb => on(dup.done, cb),
    onDuplicatesError: () => () => {},
    onDuplicatesCancelled: cb => on(dup.cancelled, cb),
    listApps: async () => {
      await wait(demoUninstallerParam === 'loading' ? 60_000 : 500)
      return demoUninstallerParam === 'empty' ? [] : demoApps.filter(a => !removedApps.has(a.path))
    },
    measureApps: async () => (await wait(900), demoAppSizes),
    getAppLeftovers: async path => (await wait(300), demoAppDetail(path)),
    uninstallApp: async (path, leftovers) => {
      await wait(800)
      removedApps.add(path)
      return demoUninstall(path, leftovers)
    },
    exploreFolder: async path => (await wait(120), demoExploreFolder(path)),
    getHistory: async () => (await wait(200), demoHistory(demoHistoryParam === 'empty')),
    compareSnapshots: async (fromId, toId) => (await wait(150), demoCompare(fromId, toId)),
    listExternalVolumes: async () => (await wait(300), demoMoveParam === 'none' ? [] : demoVolumes),
    startMoveToVolume: async (paths, mount) => {
      const total = paths.reduce((s, p) => s + demoItemBytes(p), 0)
      // `&move=moving` freezes the progress for screenshots.
      const steps = demoMoveParam === 'moving' ? [0.46] : [0.1, 0.3, 0.55, 0.8, 0.95]
      move.timers = steps.map((f, i) => setTimeout(() => {
        move.progress.forEach(cb => cb(demoMoveProgress(paths, total, f)))
      }, 250 * (i + 1)))
      if (demoMoveParam !== 'moving') {
        move.timers.push(setTimeout(() => {
          const r = demoMoveResult(paths, demoItemBytes, mount)
          r.moved.forEach(m => demoForgetFolder(m.source))
          move.done.forEach(cb => cb(r))
        }, 250 * (steps.length + 1)))
      }
    },
    cancelMove: async () => {
      move.timers.forEach(clearTimeout)
      move.cancelled.forEach(cb => cb({volume: '', moved: [], movedBytes: 0, failures: [], warnings: []}))
    },
    onMoveProgress: cb => on(move.progress, cb),
    onMoveDone: cb => on(move.done, cb),
    onMoveError: () => () => {},
    onMoveCancelled: cb => on(move.cancelled, cb),
    getSettings: async () => ({...settings}),
    saveSettings: async next => {
      settings = withSetting(next, 'thresholdGB', next.thresholdGB)
      return {...settings}
    },
    testAlert: async () => {},
    openNotificationSettings: async () => {},
    getAutoCleanStatus: async () => (await wait(150), demoAutoCleanStatus(settings.autoClean, autoRuns)),
    runAutoCleanNow: async () => {
      await wait(1200)
      const r = demoAutoCleanRun()
      autoRuns.unshift(r)
      return r
    },
    onTrayQuickClean: () => () => {},
    onTrayScan: () => () => {},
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

/**
 * Demo state of the Duplicates section: `&dup=scanning|empty|confirm` (else results in the `done` scenes).
 * `confirm` opens the Trash confirmation over the results.
 */
export const demoDuplicatesInitial = (() => {
  const none = {report: null as DuplicatesReport | null, progress: null as DuplicateProgress | null, confirm: false}
  if (inWails) return none
  const dupParam = new URLSearchParams(window.location.search).get('dup')
  if (dupParam === 'scanning') return {...none, progress: demoDuplicateProgress}
  if (dupParam === 'empty') return {...none, report: demoNoDuplicates}
  if (dupParam === 'confirm') return {...none, report: demoDuplicates, confirm: true}
  if (demoScene === 'done' || demoScene === 'clean' || demoScene === 'cleaned') return {...none, report: demoDuplicates}
  return none
})()

/**
 * Demo state of the Uninstaller section: `&apps=loading|empty|detail|confirm`. `detail` opens the
 * largest app's leftovers and `confirm` also opens the Trash confirmation.
 */
export const demoUninstallerParam: string | null = inWails
  ? null
  : new URLSearchParams(window.location.search).get('apps')

/** Demo state of the History section: `&history=empty` keeps a single scan. */
export const demoHistoryParam: string | null = inWails
  ? null
  : new URLSearchParams(window.location.search).get('history')

/** Demo-only deep link for the Space map: `&path=<folder>` opens that folder first. */
export const demoSpaceMapPath: string | null = inWails
  ? null
  : new URLSearchParams(window.location.search).get('path')

/**
 * Demo-only deep link for the move to an external drive: `&move=choose|moving|done|none` opens the
 * dialog for the largest movable file of the Overview (`none` shows no connected drive).
 */
export const demoMoveParam: string | null = inWails
  ? null
  : new URLSearchParams(window.location.search).get('move')

export function errorMessage(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return ''
}
