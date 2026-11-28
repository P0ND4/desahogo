import {useState} from 'react'
import type {SpaceItem} from '../../../shared/lib/types'
import {formatBytes, formatCount, formatPercent, percentOf} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon} from '../../../shared/components/atoms/Icon'
import {Bar} from '../../../shared/components/atoms/Bar'

interface SpaceItemRowProps {
  item: SpaceItem
  label: string
  max: number
  share: number
  highlighted: boolean
  selected: boolean
  canTrash: boolean
  onHover: (on: boolean) => void
  onClick: () => void
  onReveal: () => void
  onTrash: () => void
  /** Offers "Move to external drive…" when set. */
  onMove?: () => void
}

/** One child of the current folder in the list beside the map. */
export function SpaceItemRow(p: SpaceItemRowProps) {
  const {t, locale} = useI18n()
  const [confirming, setConfirming] = useState(false)
  const {item} = p
  const actionsVisible = p.selected || confirming
  return (
    <li className={`group relative rounded-2xl transition-colors
                    ${p.selected ? 'bg-white/[0.07] ring-1 ring-white/10' : p.highlighted ? 'bg-white/[0.05]' : 'hover:bg-white/[0.04]'}`}
        onMouseEnter={() => p.onHover(true)} onMouseLeave={() => { p.onHover(false); setConfirming(false) }}>
      <button onClick={p.onClick} className="no-drag w-full flex items-center gap-3 px-3 py-2.5 text-left cursor-default">
        <span className={`size-8 rounded-xl grid place-items-center shrink-0 text-white ${item.kind !== 'folder' ? 'map-stripes' : ''}`}
              style={{background: item.kind === 'other' ? '#3C4043' : item.color}}>
          <Icon name={item.kind === 'folder' ? 'folder' : item.kind === 'files' ? 'file' : 'layers'} size={15}/>
        </span>
        <span className="flex-1 min-w-0">
          <span className="flex items-baseline justify-between gap-2">
            <span className="truncate text-sm font-medium" title={item.path || p.label}>{p.label}</span>
            <span className="text-sm tabular-nums font-medium shrink-0">{formatBytes(item.bytes, locale)}</span>
          </span>
          <span className="flex items-baseline justify-between gap-2 text-[11px] text-muted tabular-nums mt-0.5">
            <span className="truncate">{t('spaceMap.filesCount', {count: formatCount(item.files, locale)})}</span>
            <span className="shrink-0">{formatPercent(p.share, locale)}</span>
          </span>
          <span className="block mt-1.5"><Bar percent={percentOf(item.bytes, p.max)} color={item.color} height={3}/></span>
        </span>
      </button>
      {p.canTrash && (
        <div className={`absolute right-2 top-1/2 -translate-y-1/2 flex gap-1 rounded-xl bg-surface-2/95 p-1 shadow-lg ring-1 ring-white/10
                         transition-opacity group-hover:opacity-100 group-hover:pointer-events-auto focus-within:opacity-100 focus-within:pointer-events-auto
                         ${actionsVisible ? 'opacity-100' : 'opacity-0 pointer-events-none'}`}>
          <button title={t('results.showInFinder')} aria-label={t('results.showInFinder')} onClick={p.onReveal}
                  className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-text hover:bg-white/10 cursor-default">
            <Icon name="eye" size={16}/>
          </button>
          {p.onMove && (
            <button title={t('move.action')} aria-label={t('move.action')} onClick={p.onMove}
                    className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-blue hover:bg-blue/10 cursor-default">
              <Icon name="drive" size={16}/>
            </button>
          )}
          <button title={t('results.moveToTrash')} aria-label={t('results.moveToTrash')}
                  onClick={() => (confirming ? (setConfirming(false), p.onTrash()) : setConfirming(true))}
                  className={`no-drag h-8 grid place-items-center rounded-lg cursor-default transition-all whitespace-nowrap
                    ${confirming ? 'px-2.5 bg-pink/20 text-pink text-xs font-medium' : 'w-8 text-muted hover:text-pink hover:bg-pink/10'}`}>
            {confirming ? t('results.confirmTrash') : <Icon name="trash" size={16}/>}
          </button>
        </div>
      )}
    </li>
  )
}
