// Pure helpers of the Space map section: paths, breadcrumbs and local updates. No React here.
import type {SpaceFolder, SpaceItem} from '../../../shared/lib/types'

const parts = (path: string) => path.split('/').filter(Boolean)

/** The folder above path, or null at the root. */
export function parentPath(path: string): string | null {
  const p = parts(path)
  if (p.length === 0) return null
  return '/' + p.slice(0, -1).join('/')
}

export interface Crumb {
  path: string
  /** Folder name; empty for the root, which the UI names. */
  name: string
  isRoot: boolean
  isHome: boolean
}

/** Every folder from the root down to path. */
export function breadcrumbs(path: string, home: string): Crumb[] {
  const p = parts(path)
  const crumbs: Crumb[] = [{path: '/', name: '', isRoot: true, isHome: false}]
  p.forEach((name, i) => {
    const full = '/' + p.slice(0, i + 1).join('/')
    crumbs.push({path: full, name, isRoot: false, isHome: !!home && full === home})
  })
  return crumbs
}

/** Fraction of the folder an item takes. */
export function shareOfParent(item: SpaceItem, folder: SpaceFolder): number {
  return folder.bytes > 0 ? item.bytes / folder.bytes : 0
}

export type TileLabel = 'full' | 'name' | 'none'

/** How much text fits on a tile of the given size in pixels. */
export function tileLabel(w: number, h: number): TileLabel {
  if (w >= 90 && h >= 44) return 'full'
  if (w >= 48 && h >= 20) return 'name'
  return 'none'
}

/** Only real folders can be opened, revealed or moved to the Trash from the map. */
export function isTrashable(item: SpaceItem): boolean {
  return item.kind === 'folder' && item.path !== '' && item.path !== '/'
}

/** The folder without a child that was moved to the Trash. */
export function forgetChild(folder: SpaceFolder, path: string): SpaceFolder {
  const hit = folder.children.find(c => c.kind === 'folder' && c.path === path)
  if (!hit) return folder
  return {
    ...folder,
    bytes: folder.bytes - hit.bytes,
    files: folder.files - hit.files,
    children: folder.children.filter(c => c !== hit),
  }
}
