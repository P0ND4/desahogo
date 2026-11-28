import type {IconName} from '../atoms/Icon'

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
}

export function recommendationLook(id: string): { icon: IconName; color: string } {
  return looks[id] ?? {icon: 'sparkles', color: '#9B72CB'}
}
