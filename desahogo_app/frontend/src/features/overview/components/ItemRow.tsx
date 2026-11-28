import {useState} from 'react'
import type {Item} from '../../../shared/lib/types'
import {formatBytes, formatCount, formatPercent, percentOf, shortenPath} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Icon} from '../../../shared/components/atoms/Icon'
import {Bar} from '../../../shared/components/atoms/Bar'

interface ItemRowProps {
  item: Item
  rank: number
  max: number
  listTotal: number
  home: string
  color: string
  onReveal: (path: string) => void
  onTrash: (path: string) => void
  /** Offers "Move to external drive…" when set. */
  onMove?: (item: Item) => void
}

export function ItemRow({item, rank, max, listTotal, home, color, onReveal, onTrash, onMove}: ItemRowProps) {
  const {t, locale} = useI18n()
  const [confirming, setConfirming] = useState(false)

  return (
    <div className="group relative flex items-center gap-4 px-4 py-3 rounded-2xl hover:bg-white/[0.04] transition-colors"
         onMouseLeave={() => setConfirming(false)}>
      <span className="w-5 text-right text-xs text-muted/70 tabular-nums">{rank}</span>
      <div className="size-10 rounded-xl bg-white/[0.05] grid place-items-center text-muted shrink-0">
        <Icon name={item.isGroup ? 'folder' : 'file'} size={18}/>
      </div>
      <div className="flex-1 min-w-0">
        <div className="flex items-baseline gap-2">
          <span className="truncate text-sm font-medium">{item.name}</span>
          {item.isGroup && (
            <span className="text-xs text-muted shrink-0">{t('results.files', {count: formatCount(item.files, locale)})}</span>
          )}
        </div>
        <div className="truncate text-xs text-muted/80 select-text mt-0.5" title={item.path}>
          {shortenPath(item.path, home)}
        </div>
        <div className="mt-2"><Bar percent={percentOf(item.bytes, max)} color={color} height={3}/></div>
      </div>
      <div className="text-right w-28 shrink-0">
        <div className="text-sm tabular-nums font-medium">{formatBytes(item.bytes, locale)}</div>
        <div className="text-[11px] text-muted tabular-nums">
          {t('results.itemShare', {percent: formatPercent(listTotal > 0 ? item.bytes / listTotal : 0, locale)})}
        </div>
      </div>
      <div className="absolute right-3 top-1/2 -translate-y-1/2 flex gap-1 rounded-xl bg-surface-2/95 p-1 shadow-lg ring-1 ring-white/10
                      opacity-0 pointer-events-none group-hover:opacity-100 group-hover:pointer-events-auto
                      focus-within:opacity-100 focus-within:pointer-events-auto transition-opacity">
        <button title={t('results.showInFinder')} aria-label={t('results.showInFinder')} onClick={() => onReveal(item.path)}
                className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-text hover:bg-white/10 cursor-default">
          <Icon name="eye" size={16}/>
        </button>
        {onMove && (
          <button title={t('move.action')} aria-label={t('move.action')} onClick={() => onMove(item)}
                  className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-blue hover:bg-blue/10 cursor-default">
            <Icon name="drive" size={16}/>
          </button>
        )}
        <button
          title={t('results.moveToTrash')}
          aria-label={t('results.moveToTrash')}
          onClick={() => (confirming ? onTrash(item.path) : setConfirming(true))}
          className={`no-drag h-8 grid place-items-center rounded-lg cursor-default transition-all whitespace-nowrap
            ${confirming ? 'px-2.5 bg-pink/20 text-pink text-xs font-medium' : 'w-8 text-muted hover:text-pink hover:bg-pink/10'}`}
        >
          {confirming ? t('results.confirmTrash') : <Icon name="trash" size={16}/>}
        </button>
      </div>
    </div>
  )
}
