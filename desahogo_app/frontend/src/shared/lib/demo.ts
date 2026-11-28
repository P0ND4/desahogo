// Fictitious data used when the UI runs in a plain browser (no Wails runtime).
// It powers `npm run dev` previews and the README screenshots.
import type {
  AppDetail, AppLeftover, InstalledApp, UninstallResult,
  CategoryUsage, CleanPreview, CleanResult, DuplicateFile, DuplicateGroup, DuplicateProgress, DuplicatesReport,
  DuplicatesTrashResult, Item, Overview, Recommendation, RecommendationItem, RecommendationsReport, ScanProgress,
  ScanResult, SpaceFolder, SpaceItem,
} from './types'
import {isSelectable} from './recommendations'

const HOME = '/Users/you'
const GB = 1e9

const meta: Omit<CategoryUsage, 'bytes' | 'files' | 'topItems'>[] = [
  {id: 'developer', name: 'Developer', description: 'node_modules, Xcode, simulators, package caches', color: '#D96570', reclaimable: true},
  {id: 'system', name: 'System', description: 'macOS and system-wide files', color: '#5F6368', reclaimable: false},
  {id: 'app_data', name: 'App data', description: 'Data apps keep in your Library', color: '#7B8CDE', reclaimable: false},
  {id: 'apps', name: 'Applications', description: 'Installed app bundles', color: '#4285F4', reclaimable: false},
  {id: 'photos', name: 'Photos', description: 'Images and photo libraries', color: '#34A853', reclaimable: false},
  {id: 'caches', name: 'Caches', description: 'Temporary data apps can rebuild', color: '#9B72CB', reclaimable: true},
  {id: 'videos', name: 'Videos', description: 'Movies and recordings', color: '#1E8E3E', reclaimable: false},
  {id: 'downloads', name: 'Downloads', description: 'Everything in your Downloads folder', color: '#F2A65A', reclaimable: false},
  {id: 'documents', name: 'Documents', description: 'PDFs, office files and text', color: '#8AB4F8', reclaimable: false},
  {id: 'archives', name: 'Archives & installers', description: 'zip, dmg, pkg and other archives', color: '#C58AF9', reclaimable: false},
  {id: 'trash', name: 'Trash', description: 'Files waiting in the Trash', color: '#E8817A', reclaimable: true},
  {id: 'logs', name: 'Logs', description: 'Diagnostic and log files', color: '#B07FD0', reclaimable: true},
  {id: 'audio', name: 'Audio', description: 'Music and audio files', color: '#24C1E0', reclaimable: false},
  {id: 'other', name: 'Other', description: 'Everything else', color: '#3C4043', reclaimable: false},
]

const g = (path: string, gb: number, files: number): Item =>
  ({path, name: path.split('/').pop()!, bytes: gb * GB, files, isGroup: files > 1})

const items: Record<string, Item[]> = {
  developer: [
    g(`${HOME}/Library/Containers/com.docker.docker`, 21.4, 1204),
    g(`${HOME}/Library/Developer/Xcode/DerivedData/Weather-hfkq`, 8.7, 48211),
    g(`${HOME}/Library/Developer/CoreSimulator/Devices`, 6.1, 93412),
    g('/opt/homebrew', 5.9, 81233),
    g(`${HOME}/code/storefront/node_modules`, 1.8, 120443),
    g(`${HOME}/code/landing/node_modules`, 0.9, 64012),
    g(`${HOME}/.gradle`, 0.8, 9311),
  ],
  caches: [
    g(`${HOME}/Library/Caches/com.spotify.client`, 3.1, 2411),
    g(`${HOME}/Library/Caches/Homebrew`, 1.9, 312),
    g(`${HOME}/Library/Caches/Google`, 1.2, 8122),
    g(`${HOME}/Library/Caches/com.apple.Safari`, 0.6, 1290),
  ],
  apps: [
    g('/Applications/Xcode.app', 11.2, 140221),
    g('/Applications/Final Cut Pro.app', 4.3, 12010),
    g('/Applications/Figma.app', 0.6, 410),
  ],
  videos: [g(`${HOME}/Movies/wedding-4k.mov`, 7.4, 1), g(`${HOME}/Movies/screen-recording.mov`, 2.2, 1)],
  downloads: [g(`${HOME}/Downloads/ubuntu-24.04.iso`, 5.8, 1), g(`${HOME}/Downloads/old-project`, 1.1, 3411)],
  photos: [g(`${HOME}/Pictures/Photos Library.photoslibrary`, 14.6, 31877)],
}

const sizes: Record<string, [number, number]> = {
  developer: [56.2, 1_372_187], system: [37.4, 446_173], app_data: [24.1, 189_860], apps: [26.3, 213_069],
  photos: [14.9, 31_990], caches: [8.9, 143_398], videos: [10.2, 50], downloads: [7.3, 3_421],
  documents: [2.4, 12_071], archives: [1.6, 123], trash: [1.2, 19], logs: [0.5, 3_721], audio: [0.3, 30], other: [4.8, 20_296],
}

const categories: CategoryUsage[] = meta.map(m => ({
  ...m,
  bytes: sizes[m.id][0] * GB,
  files: sizes[m.id][1],
  topItems: items[m.id] ?? [],
}))

const report = {
  totalBytes: categories.reduce((s, c) => s + c.bytes, 0),
  totalFiles: categories.reduce((s, c) => s + c.files, 0),
  categories,
  largestFiles: [
    g(`${HOME}/Library/Containers/com.docker.docker/Data/vms/0/data/Docker.raw`, 21.1, 1),
    g(`${HOME}/Movies/wedding-4k.mov`, 7.4, 1),
    g(`${HOME}/Downloads/ubuntu-24.04.iso`, 5.8, 1),
    g('/private/var/vm/swapfile0', 2.1, 1),
    g(`${HOME}/Movies/screen-recording.mov`, 2.2, 1),
  ],
}

export const demoOverview: Overview = {
  diskTotal: 245 * GB, diskFree: 18.4 * GB, hasFullDiskAccess: true, home: HOME,
  categories: meta,
}

export const demoResult: ScanResult = {report, errors: 0, durationMs: 31_088, roots: ['/']}

export const demoProgress: ScanProgress = {
  files: 1_284_551, bytes: 96.3 * GB, errors: 0, currentPath: `${HOME}/Library/Developer/CoreSimulator/Devices/9F2A/data`, done: false,
  categories: [
    {id: 'developer', bytes: 31.2 * GB}, {id: 'system', bytes: 22.8 * GB}, {id: 'apps', bytes: 17.5 * GB},
    {id: 'app_data', bytes: 11.9 * GB}, {id: 'caches', bytes: 6.1 * GB}, {id: 'photos', bytes: 4.2 * GB},
    {id: 'downloads', bytes: 1.6 * GB}, {id: 'logs', bytes: 0.4 * GB},
  ],
}

/** Pretend the demo scan started a while ago, so elapsed time and speed look real. */
export const demoScanStartedAgoMs = 14_000

export const demoPreview: CleanPreview = {
  totalBytes: 18.9 * GB,
  targets: [
    {id: 'user_caches', name: 'App caches', description: 'Temporary files apps rebuild automatically', path: `${HOME}/Library/Caches`, bytes: 6.8 * GB, items: 214},
    {id: 'user_logs', name: 'Logs', description: 'Old diagnostic and crash logs', path: `${HOME}/Library/Logs`, bytes: 0.4 * GB, items: 38},
    {id: 'xcode_derived', name: 'Xcode DerivedData', description: 'Build products Xcode regenerates', path: `${HOME}/Library/Developer/Xcode/DerivedData`, bytes: 8.7 * GB, items: 6},
    {id: 'simulator_cache', name: 'Simulator caches', description: 'iOS Simulator caches', path: `${HOME}/Library/Developer/CoreSimulator/Caches`, bytes: 2.2 * GB, items: 4},
    {id: 'npm_cache', name: 'npm cache', description: 'Downloaded npm packages', path: `${HOME}/.npm/_cacache`, bytes: 0.8 * GB, items: 3},
    {id: 'gradle_cache', name: 'Gradle cache', description: 'Downloaded Gradle dependencies and build caches', path: `${HOME}/.gradle/caches`, bytes: 0, items: 0},
  ],
}

export const demoCleanResult: CleanResult = {
  movedBytes: 18.9 * GB, movedItems: 265,
  failures: [
    {path: `${HOME}/Library/Caches/com.apple.Safari`, reason: 'Operation not permitted'},
    {path: `${HOME}/Library/Caches/com.spotify.client`, reason: 'The file is in use'},
  ],
}

const DAY = 86_400_000
/** Fixed "now" for demo dates, so screenshots are stable. */
const DEMO_NOW = Date.UTC(2026, 10, 28, 10, 0, 0)
const ri = (path: string, gb: number, daysAgo: number, name = path.split('/').pop()!): RecommendationItem =>
  ({path, name, bytes: gb * GB, modifiedMs: DEMO_NOW - daysAgo * DAY})

const rec = (r: Partial<Recommendation> & Pick<Recommendation, 'id' | 'kind'>): Recommendation => ({
  bytes: 0, items: [], commands: [], permanent: r.kind === 'command', needsAdmin: false, available: true,
  actionable: true, reason: '', detail: '', snapshots: [], purgeableBytes: 0, ...r,
})

const sum = (items: RecommendationItem[]) => items.reduce((s, i) => s + i.bytes, 0)

const deviceSupport = [
  ri(`${HOME}/Library/Developer/Xcode/iOS DeviceSupport/17.5.1 (21F90)`, 4.1, 160, 'iOS 17.5.1 (21F90)'),
  ri(`${HOME}/Library/Developer/Xcode/iOS DeviceSupport/17.0.3 (21A360)`, 3.2, 390, 'iOS 17.0.3 (21A360)'),
  ri(`${HOME}/Library/Developer/Xcode/iOS DeviceSupport/16.4.1 (20E252)`, 2.5, 560, 'iOS 16.4.1 (20E252)'),
]
const largeOld = [
  ri(`${HOME}/Movies/wedding-4k.mov`, 7.4, 410),
  ri(`${HOME}/Movies/screen-recording.mov`, 2.2, 240),
  ri(`${HOME}/Documents/VMs/windows-11.vhdx`, 0.9, 300),
]
const oldDownloads = [
  ri(`${HOME}/Downloads/ubuntu-24.04.iso`, 5.8, 210),
  ri(`${HOME}/Downloads/old-project`, 1.1, 150),
  ri(`${HOME}/Downloads/tax-forms-2024.zip`, 0.4, 330),
  ri(`${HOME}/Downloads/Figma-installer.dmg`, 0.3, 120),
]
const simulators = [
  ri(`${HOME}/Library/Developer/CoreSimulator/Devices/5D1F0C2E-7A1B-4C3D-9E8F-0A1B2C3D4E5F`, 3.4, 400, 'iPhone 14 Pro (iOS 16.4)'),
  ri(`${HOME}/Library/Developer/CoreSimulator/Devices/9F2A6B3C-1D4E-4F5A-8B6C-7D8E9F0A1B2C`, 2.7, 420, 'iPad Air (iOS 16.4)'),
]

const projectItem = (project: string, artifact: string, gb: number, idleDays: number): RecommendationItem => ({
  ...ri(`${HOME}/Projects/${project}/${artifact}`, gb, idleDays + 10, `${project}/${artifact}`),
  group: `${HOME}/Projects/${project}`, lastUsedMs: DEMO_NOW - idleDays * DAY,
})
const forgottenProjects = [
  projectItem('shop-web', 'node_modules', 1.8, 210),
  projectItem('shop-web', '.next', 0.6, 210),
  projectItem('ml-notebooks', '.venv', 2.4, 140),
  projectItem('rust-cli', 'target', 3.1, 320),
  projectItem('inventory-api', 'bin', 0.4, 180),
  projectItem('inventory-api', 'obj', 0.3, 180),
]
const runtimeItem = (id: string, name: string, gb: number, usedDaysAgo: number, newest = false): RecommendationItem => ({
  path: id, name, bytes: gb * GB, modifiedMs: 0, lastUsedMs: DEMO_NOW - usedDaysAgo * DAY,
  command: `xcrun simctl runtime delete ${id}`, deselected: newest, note: newest ? 'newest_runtime' : '',
})
const simRuntimes = [
  runtimeItem('B19B1D48-A238-4148-A805-48401E46AD77', 'iOS 26.3.1 (23D8133)', 8.4, 3, true),
  runtimeItem('0A1B2C3D-0000-4000-8000-000000000001', 'iOS 17.5 (21F79)', 7.1, 240),
  runtimeItem('0A1B2C3D-0000-4000-8000-000000000002', 'watchOS 10.5 (21T575)', 4.0, 300),
]
const android = [
  ri(`${HOME}/Library/Android/sdk/system-images/android-34/google_apis/arm64-v8a`, 6.2, 200, 'android-34/google_apis/arm64-v8a'),
  {...ri(`${HOME}/.android/avd/Pixel_8_API_34.avd`, 3.5, 60), deselected: true, note: 'emulator'},
  {...ri(`${HOME}/.android/avd/Pixel_8_API_34.ini`, 0.000001, 60), deselected: true, note: 'emulator'},
]
const ollamaItem = (name: string, gb: number): RecommendationItem =>
  ({path: name, name, bytes: gb * GB, modifiedMs: 0, command: `ollama rm ${name}`, deselected: true})
const ollama = [ollamaItem('llama3.1:70b', 39.6), ollamaItem('qwen2.5-coder:7b', 4.7), ollamaItem('nomic-embed-text:latest', 0.27)]
const lmstudio = [
  {...ri(`${HOME}/.lmstudio/models/lmstudio-community/Meta-Llama-3.1-8B-Instruct-GGUF`, 4.9, 130, 'lmstudio-community/Meta-Llama-3.1-8B-Instruct-GGUF'), deselected: true},
]
const packageCaches = [
  {...ri(`${HOME}/.nuget/packages`, 2.9, 5, 'NuGet packages'), group: 'NuGet', note: 'redownload'},
  {...ri(`${HOME}/Library/Caches/pip/http-v2`, 1.2, 9, 'pip/http-v2'), group: 'pip'},
  {...ri(`${HOME}/Library/Caches/pip/wheels`, 0.3, 9, 'pip/wheels'), group: 'pip'},
  {...ri(`${HOME}/.cargo/registry/cache`, 0.8, 30, 'Cargo registry cache'), group: 'Cargo'},
  {...ri(`${HOME}/Library/Caches/CocoaPods`, 0.6, 50, 'CocoaPods cache'), group: 'CocoaPods'},
]
const appCaches = [
  {...ri(`${HOME}/Library/Application Support/Slack/Cache`, 0.9, 1, 'Slack · Cache'), group: 'Slack'},
  {...ri(`${HOME}/Library/Application Support/Slack/Service Worker/CacheStorage`, 0.7, 1, 'Slack · CacheStorage'), group: 'Slack'},
  {...ri(`${HOME}/Library/Application Support/discord/Cache`, 0.4, 2, 'Discord · Cache'), group: 'Discord'},
  {...ri(`${HOME}/Library/Application Support/Spotify/PersistentCache`, 2.1, 1, 'Spotify · PersistentCache'),
    group: 'Spotify', deselected: true, note: 'app_running'},
]

const demoRecommendationList: Recommendation[] = [
  rec({id: 'docker_prune', kind: 'command', bytes: 14.2 * GB, commands: ['docker system prune -f']}),
  rec({id: 'large_old_files', kind: 'trash', bytes: sum(largeOld), items: largeOld}),
  rec({id: 'xcode_device_support', kind: 'trash', bytes: sum(deviceSupport), items: deviceSupport}),
  rec({id: 'old_downloads', kind: 'trash', bytes: sum(oldDownloads), items: oldDownloads}),
  rec({id: 'simulators_unavailable', kind: 'command', bytes: sum(simulators), items: simulators,
    commands: ['xcrun simctl delete unavailable']}),
  rec({id: 'brew_cleanup', kind: 'command', bytes: 1.9 * GB, commands: ['brew cleanup']}),
  rec({id: 'time_machine_snapshots', kind: 'command', needsAdmin: true, purgeableBytes: 24.6 * GB,
    snapshots: ['2026-11-26-091512', '2026-11-27-101204', '2026-11-28-083045'],
    commands: ['tmutil deletelocalsnapshots 2026-11-26-091512', 'tmutil deletelocalsnapshots 2026-11-27-101204',
      'tmutil deletelocalsnapshots 2026-11-28-083045']}),
  rec({id: 'forgotten_projects', kind: 'trash', bytes: sum(forgottenProjects), items: forgottenProjects}),
  rec({id: 'simulator_runtimes', kind: 'command', selectable: true, bytes: sum(simRuntimes), items: simRuntimes,
    commands: simRuntimes.map(i => i.command!)}),
  rec({id: 'android_emulators', kind: 'trash', bytes: sum(android), items: android}),
  rec({id: 'ollama_models', kind: 'command', selectable: true, bytes: sum(ollama), items: ollama,
    commands: ollama.map(i => i.command!)}),
  rec({id: 'lmstudio_models', kind: 'trash', bytes: sum(lmstudio), items: lmstudio}),
  rec({id: 'package_caches', kind: 'trash', bytes: sum(packageCaches), items: packageCaches}),
  rec({id: 'conda_clean', kind: 'command', bytes: 3.3 * GB, commands: ['conda clean --all --yes']}),
  rec({id: 'app_caches', kind: 'trash', bytes: sum(appCaches), items: appCaches}),
  rec({id: 'xcode_archives', kind: 'trash', available: false, actionable: false, reason: 'nothing_to_clean'}),
]

/** Demo analysis; recommendations already applied in this session report nothing to clean. */
export function demoRecommendations(applied: ReadonlySet<string>): RecommendationsReport {
  const recommendations = demoRecommendationList.map(r => applied.has(r.id)
    ? {...r, available: false, actionable: false, reason: 'nothing_to_clean', items: [], bytes: 0, snapshots: []}
    : r)
  const totalBytes = recommendations.filter(r => r.available && r.actionable).reduce((s, r) => s + r.bytes, 0)
  return {recommendations, totalBytes, analyzedAtMs: DEMO_NOW}
}

export function demoRecommendationBytes(id: string, paths: string[]): number {
  const r = demoRecommendationList.find(x => x.id === id)
  if (!r) return 0
  return isSelectable(r) ? r.items.filter(i => paths.includes(i.path)).reduce((s, i) => s + i.bytes, 0) : r.bytes
}

const MB = 1e6
const df = (path: string, mb: number, daysAgo: number, keep = false, cloned = false): DuplicateFile =>
  ({path, bytes: mb * MB, modifiedMs: DEMO_NOW - daysAgo * DAY, keep, cloned})

const dg = (id: string, files: DuplicateFile[]): DuplicateGroup => ({
  id, bytes: files[0].bytes, wastedBytes: files[0].bytes * (files.length - 1), files, cloned: files.some(f => f.cloned),
})

const demoDuplicateGroups: DuplicateGroup[] = [
  dg('g-wedding', [
    df(`${HOME}/Movies/wedding-4k.mov`, 7400, 410, true),
    df(`${HOME}/Downloads/wedding-4k (1).mov`, 7400, 380),
  ]),
  dg('g-ubuntu', [
    df(`${HOME}/Downloads/ubuntu-24.04.iso`, 5800, 210, true),
    df(`${HOME}/Documents/ISOs/ubuntu-24.04.iso`, 5800, 200),
  ]),
  dg('g-footage', [
    df(`${HOME}/Movies/Footage/drone-beach.mp4`, 1240, 300, true),
    df(`${HOME}/Desktop/drone-beach.mp4`, 1240, 120),
    df(`${HOME}/Downloads/drone-beach copy.mp4`, 1240, 95),
  ]),
  dg('g-xcode', [
    df(`${HOME}/Downloads/Xcode_16.xip`, 980, 160, true),
    df(`${HOME}/Desktop/old stuff/Xcode_16.xip`, 980, 150),
  ]),
  dg('g-sample', [
    df(`${HOME}/code/storefront/assets/hero-video.webm`, 214, 90, true),
    df(`${HOME}/code/storefront-backup/assets/hero-video.webm`, 214, 60, false, true),
    df(`${HOME}/code/storefront-v2/assets/hero-video.webm`, 214, 30, false, true),
  ]),
  dg('g-photos', [
    df(`${HOME}/Pictures/Iceland/IMG_4821.HEIC`, 4.8, 700, true),
    df(`${HOME}/Downloads/IMG_4821.HEIC`, 4.8, 40),
  ]),
  dg('g-pdf', [
    df(`${HOME}/Documents/Contracts/lease-2026.pdf`, 2.3, 330, true),
    df(`${HOME}/Downloads/lease-2026.pdf`, 2.3, 330),
    df(`${HOME}/Desktop/lease-2026 (signed).pdf`, 2.3, 320),
  ]),
]

const duplicatesReport = (groups: DuplicateGroup[]): DuplicatesReport => ({
  groups, totalWastedBytes: groups.reduce((s, g) => s + g.wastedBytes, 0), filesExamined: 18_412, errors: 0,
  durationMs: 41_300, scannedAtMs: DEMO_NOW, cloneAware: true,
})

export const demoDuplicates: DuplicatesReport = duplicatesReport(demoDuplicateGroups)

export const demoNoDuplicates: DuplicatesReport = duplicatesReport([])

export const demoDuplicateProgress: DuplicateProgress = {
  phase: 'hashing', filesExamined: 18_412, candidates: 46, compared: 19, bytesHashed: 23.6 * GB, bytesToHash: 41.2 * GB,
  currentPath: `${HOME}/Movies/Footage/drone-beach.mp4`,
}

/** Demo Trash: removes the moved copies and drops groups left with a single copy. */
export function demoTrashDuplicates(report: DuplicatesReport, paths: string[]): DuplicatesTrashResult {
  const moved = new Set(paths)
  let movedBytes = 0
  const groups = report.groups.flatMap(g => {
    const files = g.files.filter(f => !moved.has(f.path))
    movedBytes += (g.files.length - files.length) * g.bytes
    return files.length < 2 ? [] : [{...g, files, wastedBytes: g.bytes * (files.length - 1), cloned: files.some(f => f.cloned)}]
  })
  return {movedBytes, movedItems: paths.length, failures: [], report: duplicatesReport(groups)}
}

// Uninstaller: fictitious apps and leftovers.

const demoApp = (file: string, bundleId: string, version: string, gb: number, usedDaysAgo: number | null,
  extra: Partial<InstalledApp> = {}): InstalledApp => ({
  path: `/Applications/${file}.app`, name: file, bundleId, version, bytes: gb * GB,
  lastUsedMs: usedDaysAgo === null ? 0 : DEMO_NOW - usedDaysAgo * DAY, running: false, removable: true, ...extra,
})

const demoAppList: InstalledApp[] = [
  demoApp('Cascade IDE', 'dev.cascade.ide', '2026.2', 4.12, 1, {running: true}),
  demoApp('Lumen Studio', 'com.lumenstudio.app', '5.3.1', 2.86, 96),
  demoApp('Waveform', 'io.waveform.daw', '11.0', 2.31, 240),
  demoApp('Orbit Browser', 'net.orbit.browser', '131.0.2', 0.74, 0),
  demoApp('Atlas Maps', 'com.atlasmaps.desktop', '3.8', 0.52, 430),
  demoApp('Quill', 'app.quill.writer', '2.14', 0.31, 12),
  demoApp('Pocket Terminal', 'sh.pocket.terminal', '1.9.4', 0.18, 3),
  demoApp('Driftwood VPN', 'com.driftwood.vpn', '6.2', 0.09, null),
  demoApp('Fable Player', 'org.fable.player', '3.0.21', 0.16, 610, {path: '/Applications/Media/Fable Player.app', removable: false}),
  demoApp('Snapgrid', 'com.snapgrid.mac', '4.1', 0.05, 58, {path: `${HOME}/Applications/Snapgrid.app`}),
]

export const demoApps: InstalledApp[] = demoAppList.map(a => ({...a, bytes: -1}))

export const demoAppSizes: Record<string, number> = Object.fromEntries(demoAppList.map(a => [a.path, a.bytes]))

const LIB = `${HOME}/Library`
const lo = (path: string, kind: AppLeftover['kind'], mb: number, matchedBy: AppLeftover['matchedBy'] = 'bundleId'): AppLeftover =>
  ({path: `${LIB}/${path}`, kind, bytes: mb * MB, matchedBy})

const demoLeftovers: Record<string, AppLeftover[]> = {
  'dev.cascade.ide': [
    lo('Application Support/Cascade IDE', 'support', 1840, 'name'), lo('Caches/dev.cascade.ide', 'caches', 612),
    lo('Logs/Cascade IDE', 'logs', 38, 'name'), lo('Saved Application State/dev.cascade.ide.savedState', 'savedState', 0.4),
    lo('Preferences/dev.cascade.ide.plist', 'preferences', 0.02),
  ],
  'com.lumenstudio.app': [
    lo('Containers/com.lumenstudio.app', 'containers', 3420), lo('Group Containers/7QX2M4LUMN.com.lumenstudio.app', 'groupContainers', 860),
    lo('Caches/com.lumenstudio.app', 'caches', 214), lo('HTTPStorages/com.lumenstudio.app', 'webData', 1.2),
    lo('Preferences/com.lumenstudio.app.plist', 'preferences', 0.05),
    lo('LaunchAgents/com.lumenstudio.app.updater.plist', 'launchAgents', 0.004),
  ],
  'io.waveform.daw': [
    lo('Application Support/Waveform', 'support', 5210, 'name'), lo('Caches/io.waveform.daw', 'caches', 96),
    lo('Preferences/io.waveform.daw.plist', 'preferences', 0.03),
  ],
}

export function demoAppDetail(path: string): AppDetail {
  const app = demoAppList.find(a => a.path === path) ?? demoAppList[0]
  const leftovers = demoLeftovers[app.bundleId] ?? [
    lo(`Caches/${app.bundleId}`, 'caches', 42), lo(`Preferences/${app.bundleId}.plist`, 'preferences', 0.01),
  ]
  return {app, leftovers, totalBytes: app.bytes + leftovers.reduce((s, l) => s + l.bytes, 0)}
}

export function demoUninstall(path: string, leftovers: string[]): UninstallResult {
  const d = demoAppDetail(path)
  const moved = d.leftovers.filter(l => leftovers.includes(l.path))
  return {appMoved: true, movedBytes: d.app.bytes + moved.reduce((s, l) => s + l.bytes, 0), movedItems: 1 + moved.length, failures: []}
}

// Space map: a fictitious folder tree explored like the backend's size index.

interface DemoDir {
  name: string
  /** Category of the folder when its path alone says it. */
  cat?: string
  /** Bytes, file count and category of the files stored directly inside. */
  own?: [number, number, string]
  kids: DemoDir[]
}

const SPACE_MAP_CHILDREN = 80
const dir = (name: string, cat: string | undefined, kids: DemoDir[], own?: [number, number, string]): DemoDir =>
  ({name, cat, kids, own: own && [Math.round(own[0] * GB), own[1], own[2]]})
const leaf = (name: string, gb: number, files: number, cat: string, isCat = true): DemoDir =>
  dir(name, isCat ? cat : undefined, [], [gb, files, cat])

const helperFolders = Array.from({length: 96}, (_, i) =>
  leaf(`com.example.helper${String(i + 1).padStart(2, '0')}`, 0.004 + ((i * 37) % 50) / 1000, 3 + (i % 40), 'app_data'))

const demoTree: DemoDir = dir('/', undefined, [
  dir('Applications', 'apps', [
    leaf('Xcode.app', 11.2, 140_221, 'apps'), leaf('Final Cut Pro.app', 4.3, 12_010, 'apps'),
    leaf('Figma.app', 0.6, 410, 'apps'), leaf('Slack.app', 0.5, 380, 'apps'), leaf('Spotify.app', 0.3, 290, 'apps'),
  ]),
  dir('System', 'system', [
    dir('Library', 'system', [
      leaf('Frameworks', 6.1, 81_200, 'system'), leaf('PrivateFrameworks', 5.2, 64_100, 'system'),
      leaf('Caches', 1.3, 2_100, 'system'), leaf('Fonts', 0.7, 920, 'system'),
    ], [0.2, 40, 'system']),
    leaf('Applications', 2.1, 18_300, 'system'), leaf('iOSSupport', 1.4, 9_800, 'system'),
  ]),
  dir('Library', 'system', [
    dir('Developer', 'developer', [leaf('CommandLineTools', 2.9, 41_200, 'developer'), leaf('PrivateFrameworks', 0.3, 900, 'developer')]),
    leaf('Application Support', 2.6, 8_100, 'system'), leaf('Caches', 1.1, 3_200, 'caches'),
    leaf('Audio', 0.9, 412, 'audio'), leaf('Fonts', 0.8, 1_480, 'system'),
  ]),
  dir('private', 'system', [
    dir('var', 'system', [
      leaf('vm', 3.1, 3, 'system'), leaf('folders', 2.4, 31_000, 'caches'), leaf('log', 0.5, 1_800, 'logs'),
      leaf('db', 0.4, 2_400, 'system'),
    ]),
    leaf('etc', 0.01, 240, 'system'),
  ]),
  dir('opt', 'developer', [
    dir('homebrew', 'developer', [
      leaf('Cellar', 4.6, 71_000, 'developer'), leaf('Caskroom', 1.1, 120, 'developer'), leaf('lib', 0.2, 3_100, 'developer'),
    ]),
  ]),
  leaf('usr', 1.4, 23_000, 'system'),
  dir('Users', undefined, [
    leaf('Shared', 0.2, 310, 'other', false),
    dir('you', undefined, [
      dir('Library', 'app_data', [
        dir('Containers', 'app_data', [
          dir('com.docker.docker', 'developer', [
            dir('Data', 'developer', [
              dir('vms', 'developer', [dir('0', 'developer', [leaf('data', 21.1, 1, 'developer')], [0.02, 6, 'developer'])]),
              leaf('log', 0.3, 1_190, 'logs'),
            ]),
          ]),
          leaf('com.apple.mail', 2.1, 41_000, 'app_data'), leaf('com.apple.Notes', 0.4, 900, 'app_data'),
        ]),
        dir('Developer', 'developer', [
          dir('Xcode', 'developer', [
            dir('DerivedData', 'developer', [leaf('Weather-hfkq', 8.7, 48_211, 'developer'), leaf('Storefront-bxzq', 2.2, 15_020, 'developer')]),
            leaf('iOS DeviceSupport', 3.8, 22_400, 'developer'), leaf('Archives', 1.2, 340, 'developer'),
          ]),
          dir('CoreSimulator', 'developer', [leaf('Devices', 6.1, 93_412, 'developer'), leaf('Caches', 0.7, 2_200, 'developer')]),
        ]),
        dir('Caches', 'caches', [
          leaf('com.spotify.client', 3.1, 2_411, 'caches'), leaf('Homebrew', 1.9, 312, 'caches'),
          leaf('Google', 1.2, 8_122, 'caches'), leaf('com.apple.Safari', 0.6, 1_290, 'caches'),
        ]),
        dir('Application Support', 'app_data', [
          leaf('Slack', 1.6, 4_100, 'app_data'), leaf('Google', 1.4, 3_900, 'app_data'), leaf('Code', 0.9, 6_200, 'app_data'),
          ...helperFolders,
        ]),
        leaf('Mobile Documents', 3.2, 2_900, 'documents', false),
        leaf('Group Containers', 1.8, 7_700, 'app_data'),
        leaf('Logs', 0.5, 3_721, 'logs'),
      ]),
      dir('Pictures', undefined, [
        leaf('Photos Library.photoslibrary', 14.6, 31_877, 'photos'), leaf('Iceland', 0.3, 113, 'photos', false),
      ]),
      dir('Movies', undefined, [leaf('Footage', 2.8, 37, 'videos', false)], [9.6, 2, 'videos']),
      dir('code', 'developer', [
        dir('storefront', undefined, [
          leaf('node_modules', 1.8, 120_443, 'developer'), leaf('assets', 0.4, 210, 'photos', false), leaf('src', 0.05, 1_900, 'other', false),
        ], [0.001, 12, 'documents']),
        dir('landing', undefined, [leaf('node_modules', 0.9, 64_012, 'developer'), leaf('public', 0.1, 80, 'photos', false)]),
        leaf('storefront-backup', 0.6, 2_100, 'other', false),
      ]),
      dir('Downloads', 'downloads', [leaf('old-project', 1.1, 3_411, 'downloads'), leaf('Fonts', 0.08, 64, 'downloads')],
        [6.2, 23, 'downloads']),
      dir('Documents', undefined, [leaf('ISOs', 5.8, 1, 'archives', false), leaf('Contracts', 0.05, 31, 'documents', false)],
        [0.6, 412, 'documents']),
      leaf('Music', 0.3, 30, 'audio', false),
      leaf('.Trash', 1.2, 19, 'trash'),
      leaf('.npm', 0.6, 14_200, 'developer'), leaf('.gradle', 0.8, 9_311, 'developer'),
    ], [0.01, 9, 'documents']),
  ]),
], [0.000_02, 3, 'system'])

const colorOf = (cat: string) => meta.find(m => m.id === cat)?.color ?? '#3C4043'
const ownBytes = (d: DemoDir) => d.own?.[0] ?? 0
const ownFiles = (d: DemoDir) => d.own?.[1] ?? 0
const totalBytes = (d: DemoDir): number => d.kids.reduce((s, k) => s + totalBytes(k), ownBytes(d))
const totalFiles = (d: DemoDir): number => d.kids.reduce((s, k) => s + totalFiles(k), ownFiles(d))

/** Like the backend: the folder's own category, else the category of what fills it most. */
function demoCategory(d: DemoDir): string {
  if (d.cat) return d.cat
  const big = [...d.kids].sort((a, b) => totalBytes(b) - totalBytes(a))[0]
  if (!big || ownBytes(d) >= totalBytes(big)) return d.own?.[2] ?? 'other'
  return demoCategory(big)
}

function findDemoDir(path: string): {node: DemoDir, parent: DemoDir | null, path: string} {
  const parts = path.split('/').filter(Boolean)
  let node = demoTree
  let parent: DemoDir | null = null
  for (const part of parts) {
    const next = node.kids.find(k => k.name === part)
    if (!next) throw new Error(`folder is not in the space map: ${path}`)
    parent = node
    node = next
  }
  return {node, parent, path: '/' + parts.join('/')}
}

/** Demo version of the backend's ExploreFolder. */
export function demoExploreFolder(path: string): SpaceFolder {
  const {node, path: p} = findDemoDir(path)
  const entries: SpaceItem[] = node.kids.map(k => {
    const kp = p === '/' ? `/${k.name}` : `${p}/${k.name}`
    const category = demoCategory(k)
    return {path: kp, name: k.name, kind: 'folder' as const, bytes: totalBytes(k), files: totalFiles(k), items: 1, category,
      color: colorOf(category)}
  })
  if (node.own) {
    entries.push({path: p, name: '', kind: 'files', bytes: node.own[0], files: node.own[1], items: 1, category: node.own[2],
      color: colorOf(node.own[2])})
  }
  entries.sort((a, b) => b.bytes - a.bytes || a.name.localeCompare(b.name))
  let children = entries
  if (entries.length > SPACE_MAP_CHILDREN) {
    const rest = entries.slice(SPACE_MAP_CHILDREN - 1)
    children = [...entries.slice(0, SPACE_MAP_CHILDREN - 1), {
      path: '', name: '', kind: 'other', items: rest.length, category: 'other', color: colorOf('other'),
      bytes: rest.reduce((s, e) => s + e.bytes, 0), files: rest.reduce((s, e) => s + e.files, 0),
    }]
  }
  return {path: p, name: node.name, bytes: totalBytes(node), files: totalFiles(node), children}
}

/** Demo Trash for the space map: drops a folder from the fictitious tree. */
export function demoForgetFolder(path: string): void {
  try {
    const {node, parent} = findDemoDir(path)
    if (parent) parent.kids = parent.kids.filter(k => k !== node)
  } catch {
    // Not a folder of the map: nothing to forget.
  }
}
