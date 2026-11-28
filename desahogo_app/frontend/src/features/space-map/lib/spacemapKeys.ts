import type {SpaceItem} from '../../../shared/lib/types'

/** Stable identity of a map tile: folders by path, pseudo-children by kind. */
export const itemKey = (item: SpaceItem): string => (item.kind === 'folder' ? item.path : `:${item.kind}`)
