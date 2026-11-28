import {useMemo, useState, type MouseEvent} from 'react'
import type {SpaceFolder, SpaceItem} from '../../../shared/lib/types'
import {squarify} from '../lib/treemap'
import {shareOfParent, tileLabel} from '../lib/spacemap'
import {itemKey} from '../lib/spacemapKeys'
import {formatBytes, formatCount, formatPercent, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useElementSize} from '../../../shared/hooks/useElementSize'
import {Icon} from '../../../shared/components/atoms/Icon'

interface SpaceTreemapProps {
  folder: SpaceFolder
  home: string
  /** Key of the tile hovered here or in the list. */
  highlighted: string | null
  selected: string | null
  onHover: (key: string | null) => void
  onOpen: (item: SpaceItem) => void
  onSelect: (item: SpaceItem) => void
}

const GAP = 2

/** Squarified treemap of a folder's children, colored by category. */
export function SpaceTreemap({folder, home, highlighted, selected, onHover, onOpen, onSelect}: SpaceTreemapProps) {
  const {t, locale} = useI18n()
  const {ref, width, height} = useElementSize<HTMLDivElement>()
  const [pointer, setPointer] = useState<{x: number, y: number, item: SpaceItem} | null>(null)

  const tiles = useMemo(
    () => squarify(folder.children, c => c.bytes, {x: 0, y: 0, w: width, h: height}),
    [folder.children, width, height],
  )

  const label = (item: SpaceItem) => {
    if (item.kind === 'files') return t('spaceMap.ownFiles')
    if (item.kind === 'other') return t('spaceMap.otherItems', {count: formatCount(item.items, locale)})
    return item.name
  }

  const move = (e: MouseEvent, item: SpaceItem) => {
    const r = e.currentTarget.parentElement!.getBoundingClientRect()
    setPointer({x: e.clientX - r.left, y: e.clientY - r.top, item})
  }

  const tip = pointer && (() => {
    const w = 260
    const left = Math.min(Math.max(8, pointer.x + 14), Math.max(8, width - w - 8))
    const top = pointer.y + 96 > height ? Math.max(8, pointer.y - 92) : pointer.y + 16
    const item = pointer.item
    return (
      <div className="pointer-events-none absolute z-20 rounded-xl bg-surface-2/95 ring-1 ring-white/10 shadow-2xl px-3 py-2.5 backdrop-blur"
           style={{left, top, width: w}}>
        <div className="flex items-center gap-2">
          <span className="size-2.5 rounded-full shrink-0" style={{background: item.color}}/>
          <span className="text-sm font-medium truncate">{label(item)}</span>
        </div>
        {item.path && <div className="text-[11px] text-muted truncate mt-0.5">{shortenPath(item.path, home)}</div>}
        <div className="mt-1.5 grid grid-cols-2 gap-x-3 text-[11px] text-muted tabular-nums">
          <span className="text-text font-medium text-xs">{formatBytes(item.bytes, locale)}</span>
          <span className="text-right">{t('spaceMap.shareOfFolder', {percent: formatPercent(shareOfParent(item, folder), locale)})}</span>
          <span className="col-span-2">{t('spaceMap.filesCount', {count: formatCount(item.files, locale)})}</span>
        </div>
      </div>
    )
  })()

  return (
    <div ref={ref} className="relative flex-1 min-h-0 rounded-3xl bg-surface ring-1 ring-white/5 overflow-hidden"
         onMouseLeave={() => { setPointer(null); onHover(null) }}>
      {width > 0 && tiles.length === 0 && (
        <div className="absolute inset-0 grid place-items-center text-sm text-muted">{t('spaceMap.empty')}</div>
      )}
      <div key={folder.path} className="absolute inset-0 animate-map-in">
        {tiles.map(tile => {
          const item = tile.item
          const key = itemKey(item)
          const fit = tileLabel(tile.w, tile.h)
          const lit = highlighted === key || selected === key
          const radius = Math.min(tile.w, tile.h) > 28 ? 10 : 3
          const background = item.kind === 'other'
            ? 'linear-gradient(155deg, #4a4e52, #2f3236)'
            : `linear-gradient(155deg, color-mix(in srgb, ${item.color} 88%, white) 0%, ${item.color} 45%, color-mix(in srgb, ${item.color} 60%, black) 100%)`
          return (
            <div key={key} className="map-tile absolute" style={{
                   // Percentages keep the map filling its box even before a resize is measured.
                   left: `${(tile.x / width) * 100}%`, top: `${(tile.y / height) * 100}%`,
                   width: `${(tile.w / width) * 100}%`, height: `${(tile.h / height) * 100}%`,
                 }}
                 onMouseEnter={() => onHover(key)} onMouseMove={e => move(e, item)}>
              <button
                aria-label={`${label(item)}, ${formatBytes(item.bytes, locale)}`}
                onClick={() => (item.kind === 'folder' ? onOpen(item) : onSelect(item))}
                onContextMenu={e => { e.preventDefault(); onSelect(item) }}
                className={`no-drag absolute overflow-hidden text-left cursor-default transition-[filter,box-shadow] duration-150
                  ${item.kind === 'files' || item.kind === 'other' ? 'map-stripes' : ''}
                  ${lit ? 'brightness-115 ring-2 ring-white/70 z-10' : 'ring-1 ring-black/25 hover:brightness-110'}`}
                style={{inset: GAP / 2, borderRadius: radius, backgroundColor: item.color, background}}
              >
                <span className="absolute inset-0 bg-[linear-gradient(180deg,rgba(255,255,255,0.10),transparent_40%)]"
                      style={{borderRadius: radius}}/>
                {fit !== 'none' && (
                  <span className="relative flex flex-col px-2.5 py-2 min-w-0 text-white [text-shadow:0_1px_2px_rgba(0,0,0,0.45)]">
                    <span className="flex items-center gap-1.5 min-w-0">
                      {fit === 'full' && item.kind === 'folder' && tile.w > 120 && <Icon name="folder" size={13} className="shrink-0 opacity-80"/>}
                      <span className={`truncate font-medium ${tile.w > 180 && tile.h > 80 ? 'text-sm' : 'text-xs'}`}>{label(item)}</span>
                    </span>
                    {fit === 'full' && (
                      <span className="text-[11px] tabular-nums opacity-85">{formatBytes(item.bytes, locale)}</span>
                    )}
                  </span>
                )}
              </button>
            </div>
          )
        })}
      </div>
      {tip}
    </div>
  )
}
