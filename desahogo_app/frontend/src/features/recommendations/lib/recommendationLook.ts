import type {IconName} from '../../../shared/components/atoms/Icon'

/** Visual identity of each recommendation. */
const looks: Record<string, { icon: IconName; color: string }> = {
  docker_prune: {icon: 'layers', color: '#4285F4'},
  brew_cleanup: {icon: 'mug', color: '#F2A65A'},
  simulators_unavailable: {icon: 'backups', color: '#8AB4F8'},
  xcode_device_support: {icon: 'developer', color: '#D96570'},
  xcode_archives: {icon: 'archives', color: '#C58AF9'},
  old_downloads: {icon: 'downloads', color: '#34A853'},
  large_old_files: {icon: 'file', color: '#9B72CB'},
  time_machine_snapshots: {icon: 'clock', color: '#24C1E0'},
  forgotten_projects: {icon: 'folder', color: '#F2A65A'},
  simulator_runtimes: {icon: 'backups', color: '#8AB4F8'},
  android_emulators: {icon: 'backups', color: '#34A853'},
  ollama_models: {icon: 'system', color: '#E8EAED'},
  lmstudio_models: {icon: 'system', color: '#C58AF9'},
  package_caches: {icon: 'package', color: '#D96570'},
  conda_clean: {icon: 'package', color: '#43B02A'},
  app_caches: {icon: 'caches', color: '#E01E5A'},
}

export function recommendationLook(id: string): { icon: IconName; color: string } {
  return looks[id] ?? {icon: 'sparkles', color: '#9B72CB'}
}
